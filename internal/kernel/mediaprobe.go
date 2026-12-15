// Size and length of a local media file, so uploads keep their shape.

package kernel

import (
	"context"
	"encoding/json"
	"image"
	_ "image/gif"  // register decoders for image.DecodeConfig
	_ "image/jpeg" // register decoders for image.DecodeConfig
	_ "image/png"  // register decoders for image.DecodeConfig
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	_ "golang.org/x/image/webp" // register decoders for image.DecodeConfig
)

// MediaInfo is what a client needs to lay a file out before it loads.
// Zero fields are unknown.
type MediaInfo struct {
	W, H     int     // display size: rotation and pixel aspect applied
	Duration float64 // seconds
	HasAudio bool
}

const probeTimeout = 30 * time.Second

// ProbeMedia reads a local image's or video's display size and a video's
// length. Videos need ffprobe on PATH; without it, or on any error, the
// result is empty and the upload goes out as before.
func ProbeMedia(ctx context.Context, path, mimeType string) MediaInfo {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return probeImage(path)
	case strings.HasPrefix(mimeType, "video/"):
		return probeVideo(ctx, path)
	}
	return MediaInfo{}
}

func probeImage(path string) MediaInfo {
	f, err := os.Open(path)
	if err != nil {
		return MediaInfo{}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return MediaInfo{}
	}
	return MediaInfo{W: cfg.Width, H: cfg.Height}
}

type ffStream struct {
	Type string `json:"codec_type"`
	W    int    `json:"width"`
	H    int    `json:"height"`
	SAR  string `json:"sample_aspect_ratio"`
	Tags struct {
		Rotate string `json:"rotate"`
	} `json:"tags"`
	SideData []struct {
		Rotation float64 `json:"rotation"`
	} `json:"side_data_list"`
}

func probeVideo(ctx context.Context, path string) MediaInfo {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return MediaInfo{}
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file",
		// Whole sections: -show_entries names for side data differ between
		// ffprobe versions, and phone rotation lives there.
		"-show_format", "-show_streams", "-of", "json", path).Output()
	if err != nil {
		return MediaInfo{}
	}
	return parseFFProbe(out)
}

func parseFFProbe(out []byte) MediaInfo {
	var raw struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
		Streams []ffStream `json:"streams"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return MediaInfo{}
	}
	var mi MediaInfo
	mi.Duration, _ = strconv.ParseFloat(raw.Format.Duration, 64)
	seenVideo := false
	for _, s := range raw.Streams {
		switch s.Type {
		case "audio":
			mi.HasAudio = true
		case "video":
			if seenVideo || s.W <= 0 || s.H <= 0 {
				continue
			}
			seenVideo = true
			mi.W, mi.H = displaySize(s)
		}
	}
	return mi
}

// displaySize applies the pixel aspect ratio and a quarter-turn rotation,
// which phones record as metadata instead of turning the frames.
func displaySize(s ffStream) (int, int) {
	w, h := s.W, s.H
	if num, den, ok := strings.Cut(s.SAR, ":"); ok {
		n, _ := strconv.Atoi(num)
		d, _ := strconv.Atoi(den)
		if n > 0 && d > 0 && n != d {
			w = int(math.Round(float64(w) * float64(n) / float64(d)))
		}
	}
	rot := 0.0
	if r, err := strconv.ParseFloat(s.Tags.Rotate, 64); err == nil {
		rot = r
	}
	for _, sd := range s.SideData {
		if sd.Rotation != 0 {
			rot = sd.Rotation
		}
	}
	if q := int(math.Round(math.Abs(rot))) % 180; q == 90 {
		w, h = h, w
	}
	return w, h
}

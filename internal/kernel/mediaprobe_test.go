package kernel

import (
	"context"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParseFFProbe(t *testing.T) {
	cases := []struct {
		name string
		json string
		want MediaInfo
	}{
		{"landscape", `{"format":{"duration":"12.5"},"streams":[{"codec_type":"video","width":1920,"height":1080},{"codec_type":"audio"}]}`,
			MediaInfo{W: 1920, H: 1080, Duration: 12.5, HasAudio: true}},
		{"phone portrait via side data", `{"format":{"duration":"3"},"streams":[{"codec_type":"video","width":1920,"height":1080,"side_data_list":[{"rotation":-90}]}]}`,
			MediaInfo{W: 1080, H: 1920, Duration: 3}},
		{"old rotate tag", `{"format":{},"streams":[{"codec_type":"video","width":640,"height":480,"tags":{"rotate":"270"}}]}`,
			MediaInfo{W: 480, H: 640}},
		{"upside down keeps shape", `{"format":{},"streams":[{"codec_type":"video","width":640,"height":480,"side_data_list":[{"rotation":180}]}]}`,
			MediaInfo{W: 640, H: 480}},
		{"anamorphic", `{"format":{},"streams":[{"codec_type":"video","width":720,"height":576,"sample_aspect_ratio":"16:11"}]}`,
			MediaInfo{W: 1047, H: 576}},
		{"cover art first is skipped when empty", `{"format":{},"streams":[{"codec_type":"video","width":0,"height":0},{"codec_type":"video","width":320,"height":240}]}`,
			MediaInfo{W: 320, H: 240}},
		{"garbage", `nope`, MediaInfo{}},
	}
	for _, c := range cases {
		if got := parseFFProbe([]byte(c.json)); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestProbeMediaFiles(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "a.png")
	f, err := os.Create(img)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 30, 70))); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if got := ProbeMedia(context.Background(), img, "image/png"); got.W != 30 || got.H != 70 {
		t.Errorf("png: %+v", got)
	}
	if got := ProbeMedia(context.Background(), filepath.Join(dir, "missing.mp4"), "video/mp4"); got != (MediaInfo{}) {
		t.Errorf("missing file: %+v", got)
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not on PATH")
	}
	vid := filepath.Join(dir, "v.mp4")
	out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc=size=320x180:rate=10:duration=2",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", vid).CombinedOutput()
	if err != nil {
		t.Skipf("ffmpeg cannot make a clip: %v %s", err, out)
	}
	got := ProbeMedia(context.Background(), vid, "video/mp4")
	if got.W != 320 || got.H != 180 || got.Duration < 1.9 || got.Duration > 2.1 {
		t.Errorf("mp4: %+v", got)
	}
	// A phone clip: frames stored landscape, played portrait.
	rot := filepath.Join(dir, "r.mp4")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-i", vid, "-c", "copy", "-metadata:s:v:0", "rotate=90", rot).CombinedOutput(); err != nil {
		if out, err = exec.Command("ffmpeg", "-v", "error", "-display_rotation", "90", "-i", vid, "-c", "copy", rot).CombinedOutput(); err != nil {
			t.Skipf("this ffmpeg cannot tag rotation: %s", out)
		}
	}
	if got := ProbeMedia(context.Background(), rot, "video/mp4"); got.W != 180 || got.H != 320 {
		t.Errorf("rotated mp4: %+v", got)
	}
}

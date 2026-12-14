// Package contracts holds the public APIs that modules offer each other and
// the kernel.
//
// A module never imports another module. When code needs something another
// module owns, it depends on that module's interface here; the composition
// root (internal/app) passes in the module that implements it. This package
// imports nothing of ours.
package contracts

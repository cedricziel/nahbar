package api

// Commit is the git commit of the build. The image build sets it with
// -ldflags -X; a local build reports "dev".
var Commit = "dev"

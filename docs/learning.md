# Learning log

## Phase 0 — introduced, pending practice

A module groups packages under the path in go.mod. The command directory holds one package. The special package main with func main() builds an executable. The fmt import makes Println available for writing a line to standard output.

Go excludes files ending in _test.go from regular builds. During go test, an Example function with an Output comment becomes an executable example. The runner captures standard output and compares it with the comment. This checks the command's visible behaviour only.

Practice predicting a test failure before running it. Record what surprised you and what you can now explain independently.

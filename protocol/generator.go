package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	protoPaths := []string{
		"protocol/accountservice/",
	}
	files := []string{}

	for _, protoPath := range protoPaths {
		if err := filepath.Walk(protoPath, func(_ string, info os.FileInfo, err error) error {
			if err != nil {
				panic(err)
			}
			// ignore directory
			if info.IsDir() {
				return nil
			}

			// only process .proto files
			if filename := info.Name(); filepath.Ext(filename) == ".proto" {
				files = append(files, filename)
			}

			return nil
		}); err != nil {
			panic(err)
		}

		// generate proto files
		for i := range files {
			cmd := exec.Command(
				"protoc",
				"--go_out", ".",
				"--go_opt", "=paths=source_relative",
				"--proto_path", protoPath,
				"--go-grpc_out", "require_unimplemented_servers=false:.",
				"--go-grpc_opt", "=paths=source_relative",
				"--proto_path", "/usr/local/include",
				protoPath+files[i],
			)
			if err := cmd.Run(); err != nil {
				log.Println(err)
			}
		}
	}
}

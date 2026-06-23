package main

import (
	"flag"
	"log"
	"path/filepath"

	"github.com/vovec853-ops/avatargen/pkg/avatargen"
)

func main() {
	email := flag.String("email", "", "email address for avatar generation")
	output := flag.String("output", "./avatar.png", "output file path")
	flag.Parse()

	if *email == "" {
		log.Fatal("email is required, use -email flag")
	}

	cfg := avatargen.DefaultConfig()
	cfg.OutputPath = filepath.Dir(*output)
	cfg.OutputName = filepath.Base(*output)

	gen, err := avatargen.New(cfg)
	if err != nil {
		log.Fatalf("failed to create generator: %v", err)
	}

	result, err := gen.Generate(*email)
	if err != nil {
		log.Fatalf("failed to generate avatar: %v", err)
	}

	log.Printf("Avatar saved to: %s", result.FilePath)
	log.Printf("Avatar color: %s", result.HexColor)
}

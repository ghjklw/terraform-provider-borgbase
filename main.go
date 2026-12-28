package main

import (
	"context"
	"flag"
	"log"

	"github.com/gjabell/terraform-provider-borgbase/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// Format examples.
//go:generate terraform fmt -recursive ./examples/

// Generate docs.
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs

var (
	// Set by the package build.
	version string = "dev"
)

func main() {
	var debug bool

	flag.BoolVar(
		&debug,
		"debug",
		false,
		"set to true to run the provider with support for debuggers like delve",
	)
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "github.com/ghjklw/borgbase",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), provider.New(version), opts)

	if err != nil {
		log.Fatal(err.Error())
	}
}

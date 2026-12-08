package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/josemjsilva/terraform-provider-bitwarden/internal/provider"
)

// Generate the registry docs in docs/ from the schema, templates/ and examples/.
//go:generate terraform fmt -recursive ./examples/
//go:generate go tool tfplugindocs generate --provider-name bitwarden

// Set by the release build.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers like delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/josemjsilva/bitwarden",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}

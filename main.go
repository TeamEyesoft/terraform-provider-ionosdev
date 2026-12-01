package main

import (
	"flag"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"

	"github.com/TeamEyesoft/terraform-provider-ionosdev/internal/provider"
)

// Set by goreleaser
var (
	version = "dev"
	commit  = "none"
)

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "Start the provider in debug mode (for debuggers such as delve)")
	flag.Parse()

	plugin.Serve(&plugin.ServeOpts{
		GRPCProviderFunc: func() tfprotov5.ProviderServer { return provider.NewServer() },
		ProviderAddr:     "registry.terraform.io/teameyesoft/ionosdev",
		Debug:            debug,
	})
}

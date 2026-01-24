package main

import (
	"os"

	"github.com/alecthomas/kong"
	approvedeps "github.com/shmokmt/gh-approve-deps"
)

func main() {
	cli := &approvedeps.CLI{}
	ctx := kong.Parse(cli,
		kong.Name("gh-approve-deps"),
		kong.Description("Approve and merge Dependabot/Renovate PRs"),
		kong.UsageOnError(),
	)

	if err := cli.Run(); err != nil {
		ctx.Errorf("%v", err)
		os.Exit(1)
	}
}

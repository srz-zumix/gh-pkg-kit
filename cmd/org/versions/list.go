package versions

import (
	"fmt"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewListCmd creates a command to list package versions for an organization
func NewListCmd() *cobra.Command {
	var (
		owner       string
		packageType string
		state       string
		output      render.RendererOptions
	)

	cmd := &cobra.Command{
		Use:   "list <package-name>",
		Short: "List package versions for an organization",
		Long:  `Lists package versions for a package owned by an organization.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			packageName := args[0]
			ctx := cmd.Context()
			repo, err := parser.Repository(parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return err
			}
			g, err := gh.NewGitHubClientWithRepo(repo)
			if err != nil {
				return err
			}
			versions, err := gh.ListOrgPackageVersions(ctx, g, repo, packageType, packageName, state)
			if err != nil {
				return err
			}
			r := render.NewRenderer(output)
			if err := r.RenderPackageVersions(versions, nil); err != nil {
				return fmt.Errorf("render package versions: %w", err)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVarP(&owner, "owner", "o", "", "Owner ([HOST/]OWNER, defaults to current repository owner)")
	cmdutil.StringEnumFlag(cmd, &packageType, "type", "T", "", gh.PackageTypes, "Package type")
	_ = cmd.MarkFlagRequired("type")
	cmdutil.StringEnumFlag(cmd, &state, "state", "s", "", []string{"active", "deleted"}, "Package state")
	cmdflags.AddRendererFormatFlags(cmd, &output)
	return cmd
}

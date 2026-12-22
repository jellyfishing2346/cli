package aclentry

import (
	"context"
	"io"

	"github.com/fastly/go-fastly/v19/fastly"

	"github.com/fastly/cli/pkg/argparser"
	"github.com/fastly/cli/pkg/global"
	"github.com/fastly/cli/pkg/text"
)

// NewDeleteCommand returns a usable command registered under the parent.
func NewDeleteCommand(parent argparser.Registerer, g *global.Data) *DeleteCommand {
	c := DeleteCommand{
		Base: argparser.Base{
			Globals: g,
		},
	}
	c.CmdClause = parent.Command("delete", "Delete an ACL entry from a specified ACL").Alias("remove")

	// Required: exactly one of --acl-id or --acl-name.
	c.CmdClause.Flag("acl-id", aclIDFlagDesc).StringVar(&c.aclID)
	c.CmdClause.Flag("acl-name", aclNameFlagDesc).Action(c.aclName.Set).StringVar(&c.aclName.Value)

	// Required.
	c.CmdClause.Flag("id", "Alphanumeric string identifying an ACL Entry").Required().StringVar(&c.id)

	// Optional.
	c.RegisterFlag(argparser.StringFlagOpts{
		Name:        argparser.FlagServiceIDName,
		Description: argparser.FlagServiceIDDesc,
		Dst:         &g.Manifest.Flag.ServiceID,
		Short:       's',
	})
	c.RegisterFlag(argparser.StringFlagOpts{
		Action:      c.serviceName.Set,
		Name:        argparser.FlagServiceName,
		Description: argparser.FlagServiceNameDesc,
		Dst:         &c.serviceName.Value,
	})

	return &c
}

// DeleteCommand calls the Fastly API to delete an appropriate resource.
type DeleteCommand struct {
	argparser.Base

	aclID       string
	aclName     argparser.OptionalString
	id          string
	serviceName argparser.OptionalServiceNameID
}

// Exec invokes the application logic for the command.
func (c *DeleteCommand) Exec(_ io.Reader, out io.Writer) error {
	if err := validateACLFlags(c.aclID, c.aclName); err != nil {
		return err
	}

	serviceID, source, flag, err := argparser.ServiceID(c.serviceName, *c.Globals.Manifest, c.Globals.APIClient, c.Globals.ErrLog)
	if err != nil {
		return err
	}
	if c.Globals.Verbose() {
		argparser.DisplayServiceID(serviceID, flag, source, out)
	}

	c.aclID, err = resolveACLID(c.Globals.APIClient, serviceID, c.aclID, c.aclName)
	if err != nil {
		c.Globals.ErrLog.AddWithContext(err, map[string]any{
			"Service ID": serviceID,
			"ACL name":   c.aclName.Value,
		})
		return err
	}

	input := c.constructInput(serviceID)
	err = c.Globals.APIClient.DeleteACLEntry(context.TODO(), input)
	if err != nil {
		c.Globals.ErrLog.AddWithContext(err, map[string]any{
			"Service ID": serviceID,
		})
		return err
	}

	text.Success(out, "Deleted ACL entry '%s' (service: %s)", input.EntryID, serviceID)
	return nil
}

// constructInput transforms values parsed from CLI flags into an object to be used by the API client library.
func (c *DeleteCommand) constructInput(serviceID string) *fastly.DeleteACLEntryInput {
	var input fastly.DeleteACLEntryInput

	input.ACLID = c.aclID
	input.EntryID = c.id
	input.ServiceID = serviceID

	return &input
}

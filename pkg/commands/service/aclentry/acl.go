package aclentry

import (
	"context"
	"errors"
	"fmt"

	"github.com/fastly/go-fastly/v19/fastly"

	"github.com/fastly/cli/pkg/api"
	"github.com/fastly/cli/pkg/argparser"
	fsterr "github.com/fastly/cli/pkg/errors"
)

const (
	aclIDFlagDesc   = "Alphanumeric string identifying an ACL (or use --acl-name)"
	aclNameFlagDesc = "The name of the ACL (looked up on the active service version, or the latest if none is active)"
)

var (
	errNoACL = fsterr.RemediationError{
		Inner:       errors.New("error parsing arguments: must provide --acl-id or --acl-name"),
		Remediation: "Pass the ACL's ID with --acl-id, or its name with --acl-name.",
	}
	errACLIDNameCombo = fsterr.RemediationError{
		Inner:       errors.New("invalid flag combination, --acl-id and --acl-name"),
		Remediation: "Use either --acl-id or --acl-name, not both.",
	}
)

// validateACLFlags checks that exactly one of --acl-id or --acl-name was given.
func validateACLFlags(aclID string, aclName argparser.OptionalString) error {
	switch {
	case aclID != "" && aclName.WasSet:
		return errACLIDNameCombo
	case aclID == "" && (!aclName.WasSet || aclName.Value == ""):
		return errNoACL
	}
	return nil
}

// resolveACLID returns the ACL ID to use. If --acl-name was given, it looks
// the ACL up by name on the service's active version, falling back to the
// latest version when no version is active. ACL entries are unversioned, so
// any version that has the ACL gives the same ID.
func resolveACLID(client api.Interface, serviceID, aclID string, aclName argparser.OptionalString) (string, error) {
	if !aclName.WasSet {
		return aclID, nil
	}

	var version argparser.OptionalServiceVersion
	v, err := version.Parse(serviceID, client)
	if err != nil {
		return "", err
	}

	acl, err := client.GetACL(context.TODO(), &fastly.GetACLInput{
		Name:           aclName.Value,
		ServiceID:      serviceID,
		ServiceVersion: fastly.ToValue(v.Number),
	})
	if err != nil {
		return "", fmt.Errorf("error looking up ACL '%s' on service version %d: %w", aclName.Value, fastly.ToValue(v.Number), err)
	}
	return fastly.ToValue(acl.ACLID), nil
}

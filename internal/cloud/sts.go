package cloud

import (
	"context"
	"fmt"
	"strings"
)

// GetCallerIdentity returns the Alibaba Cloud account ID that owns an
// AccessKey. It is a read-only STS call and lets the MNS read-only listener
// construct the account-scoped MNS endpoint without asking the user to enter
// an additional account ID.
func GetCallerIdentity(ctx context.Context, accessKey, secret string) (string, error) {
	client := &RPCClient{
		Endpoint:  "https://sts.aliyuncs.com",
		Version:   "2015-04-01",
		Product:   "Sts",
		AccessKey: strings.TrimSpace(accessKey),
		Secret:    strings.TrimSpace(secret),
	}
	result, err := client.Call(ctx, "GetCallerIdentity", nil)
	if err != nil {
		return "", err
	}
	accountID := strings.TrimSpace(stringValue(result["AccountId"]))
	if accountID == "" {
		return "", fmt.Errorf("STS GetCallerIdentity returned no AccountId")
	}
	return accountID, nil
}

package serve

import (
	"fmt"
	"os"
	"strconv"

	"github.com/flanksource/gavel/remote"
)

// The unit or pod of a gavel-proxy builder's ssh listener describes the builder with these, next to ProxySocketEnv.
const (
	// ProxyAPIPortEnv is the port of the builder's HTTPS API on this host. Unset is a builder without one.
	ProxyAPIPortEnv = "GAVEL_PROXY_API_PORT"
	// ProxyKubernetesEnv is true when a cluster runs the builder.
	ProxyKubernetesEnv = "GAVEL_PROXY_KUBERNETES"
)

// proxyInfoFromEnv is the builder this listener belongs to.
func proxyInfoFromEnv() (*remote.ProxyInfo, error) {
	var info remote.ProxyInfo
	if raw, ok := os.LookupEnv(ProxyAPIPortEnv); ok {
		port, err := strconv.ParseUint(raw, 10, 16)
		if err != nil || port == 0 {
			return nil, fmt.Errorf("%s %q: want a port from 1 to 65535", ProxyAPIPortEnv, raw)
		}
		info.APIPort = int(port)
	}
	if raw, ok := os.LookupEnv(ProxyKubernetesEnv); ok {
		kubernetes, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("%s %q: want true or false", ProxyKubernetesEnv, raw)
		}
		info.Kubernetes = kubernetes
	}
	return &info, nil
}

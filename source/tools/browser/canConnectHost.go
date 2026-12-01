package browser

import utils_capabilities "exocomp/utils/capabilities"
import "context"
import "net"
import "time"

func canConnectHost(capabilities *utils_capabilities.Set, host string) bool {

	if capabilities == nil || capabilities.HasNetwork() == false {
		return false
	} else if capabilities.CanConnect(host) == true {
		return true
	} else if net.ParseIP(host) != nil {
		return false
	} else {

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		addresses, err0 := net.DefaultResolver.LookupIPAddr(ctx, host)

		if err0 == nil {

			for _, address := range addresses {

				if capabilities.CanConnectIP(address.IP) == true {
					return true
				}

			}

		}

		return false

	}

}

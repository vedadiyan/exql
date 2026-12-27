/*
 * Copyright 2025 Pouya Vedadiyan
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package ip provides the functions of the library ip.
package ip

import (
	"fmt"
	"net"
	"strconv"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// isValidIP returns the function ip.isValidIP.
// Checks if a string is a valid IP address (IPv4 or IPv6).

// isValidIP returns the function ip.isValidIP.
// Checks if a string is a valid IP address (IPv4 or IPv6).
func isValidIP() (string, lang.Function) {
	name := "isValidIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		return lang.BoolValue(ip != nil), nil
	}
	return name, fn
}

// isIPv4 returns the function ip.isIPv4.
// Checks if a string is a valid IPv4 address.

// isIPv4 returns the function ip.isIPv4.
// Checks if a string is a valid IPv4 address.
func isIPv4() (string, lang.Function) {
	name := "isIPv4"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return lang.BoolValue(false), nil
		}
		return lang.BoolValue(ip.To4() != nil), nil
	}
	return name, fn
}

// isIPv6 returns the function ip.isIPv6.
// Checks if a string is a valid IPv6 address.

// isIPv6 returns the function ip.isIPv6.
// Checks if a string is a valid IPv6 address.
func isIPv6() (string, lang.Function) {
	name := "isIPv6"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return lang.BoolValue(false), nil
		}
		return lang.BoolValue(ip.To4() == nil && ip.To16() != nil), nil
	}
	return name, fn
}

// isPrivateIP returns the function ip.isPrivateIP.
// Checks if an IP address is in a private address range.

// isPrivateIP returns the function ip.isPrivateIP.
// Checks if an IP address is in a private address range.
func isPrivateIP() (string, lang.Function) {
	name := "isPrivateIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}
		return lang.BoolValue(ip.IsPrivate()), nil
	}
	return name, fn
}

// isLoopbackIP returns the function ip.isLoopbackIP.
// Checks if an IP address is a loopback address.

// isLoopbackIP returns the function ip.isLoopbackIP.
// Checks if an IP address is a loopback address.
func isLoopbackIP() (string, lang.Function) {
	name := "isLoopbackIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}
		return lang.BoolValue(ip.IsLoopback()), nil
	}
	return name, fn
}

// isMulticastIP returns the function ip.isMulticastIP.
// Checks if an IP address is a multicast address.

// isMulticastIP returns the function ip.isMulticastIP.
// Checks if an IP address is a multicast address.
func isMulticastIP() (string, lang.Function) {
	name := "isMulticastIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}
		return lang.BoolValue(ip.IsMulticast()), nil
	}
	return name, fn
}

// isLinkLocalIP returns the function ip.isLinkLocalIP.
// Checks if an IP address is a link-local address.

// isLinkLocalIP returns the function ip.isLinkLocalIP.
// Checks if an IP address is a link-local address.
func isLinkLocalIP() (string, lang.Function) {
	name := "isLinkLocalIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}
		return lang.BoolValue(ip.IsLinkLocalUnicast()), nil
	}
	return name, fn
}

// cidrMatch returns the function ip.cidrMatch.
// Checks if an IP address falls within a CIDR range.

// cidrMatch returns the function ip.cidrMatch.
// Checks if an IP address falls within a CIDR range.
func cidrMatch() (string, lang.Function) {
	name := "cidrMatch"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		ipStr, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: ip %w", name, err)
		}
		cidrStr, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: cidr %w", name, err)
		}

		_, network, err := net.ParseCIDR(string(cidrStr))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid CIDR '%s': %w", name, string(cidrStr), err)
		}
		ipAddr := net.ParseIP(string(ipStr))
		if ipAddr == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(ipStr))
		}

		return lang.BoolValue(network.Contains(ipAddr)), nil
	}
	return name, fn
}

// cidrContains returns the function ip.cidrContains.
// Alias for cidrMatch() - checks if IP is contained in CIDR range.

// cidrContains returns the function ip.cidrContains.
// Alias for cidrMatch() - checks if IP is contained in CIDR range.
func cidrContains() (string, lang.Function) {
	name := "cidrContains"
	_, cidrMatch := cidrMatch()
	fn := func(args []lang.Value) (lang.Value, error) {
		return cidrMatch(args)
	}
	return name, fn
}

// ipInRange returns the function ip.IPInRange.
// Checks if an IP address falls within a specified range.

// ipInRange returns the function ip.IPInRange.
// Checks if an IP address falls within a specified range.
func ipInRange() (string, lang.Function) {
	name := "IPInRange"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 3 {
			return nil, lib.ArgumentError(name, 3)
		}
		ipStr, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: ip %w", name, err)
		}
		startStr, err := lib.ToString(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: start ip %w", name, err)
		}
		endStr, err := lib.ToString(args[2])
		if err != nil {
			return nil, fmt.Errorf("%s: end ip %w", name, err)
		}

		ipAddr := net.ParseIP(string(ipStr))
		startAddr := net.ParseIP(string(startStr))
		endAddr := net.ParseIP(string(endStr))

		if ipAddr == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(ipStr))
		}
		if startAddr == nil {
			return nil, fmt.Errorf("%s: invalid start IP address '%s'", name, string(startStr))
		}
		if endAddr == nil {
			return nil, fmt.Errorf("%s: invalid end IP address '%s'", name, string(endStr))
		}

		if ipAddr.To4() != nil && startAddr.To4() != nil && endAddr.To4() != nil {
			ipInt := ipv4ToInt(ipAddr.To4())
			startInt := ipv4ToInt(startAddr.To4())
			endInt := ipv4ToInt(endAddr.To4())
			return lang.BoolValue(ipInt >= startInt && ipInt <= endInt), nil
		} else if ipAddr.To16() != nil && startAddr.To16() != nil && endAddr.To16() != nil {
			return lang.BoolValue(compareIPv6(ipAddr.To16(), startAddr.To16()) >= 0 &&
				compareIPv6(ipAddr.To16(), endAddr.To16()) <= 0), nil
		}

		return nil, fmt.Errorf("%s: IP addresses must be of the same type (IPv4 or IPv6)", name)
	}
	return name, fn
}

// cidrNetworkAddress returns the function ip.cidrNetwork.
// Extracts the network address from a CIDR notation.

// cidrNetworkAddress returns the function ip.cidrNetwork.
// Extracts the network address from a CIDR notation.
func cidrNetworkAddress() (string, lang.Function) {
	name := "cidrNetwork"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		_, network, err := net.ParseCIDR(string(str))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid CIDR '%s': %w", name, string(str), err)
		}

		return lang.StringValue(network.IP.String()), nil
	}
	return name, fn
}

// cidrBroadcastAddress returns the function ip.cidrBroadcast.
// Calculates the broadcast address for an IPv4 CIDR range.

// cidrBroadcastAddress returns the function ip.cidrBroadcast.
// Calculates the broadcast address for an IPv4 CIDR range.
func cidrBroadcastAddress() (string, lang.Function) {
	name := "cidrBroadcast"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		_, network, err := net.ParseCIDR(string(str))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid CIDR '%s': %w", name, string(str), err)
		}
		ip := network.IP.To4()
		mask := net.IP(network.Mask).To4()
		if ip == nil || mask == nil {
			return nil, fmt.Errorf("%s: IPv6 doesn't have broadcast addresses", name)
		}
		broadcast := make(net.IP, 4)
		for i := range ip {
			broadcast[i] = ip[i] | (^mask[i])
		}
		return lang.StringValue(broadcast.String()), nil
	}
	return name, fn
}

// cidrHostCount returns the function ip.cidrHostCount.
// Calculates the number of host addresses in a CIDR range.

// cidrHostCount returns the function ip.cidrHostCount.
// Calculates the number of host addresses in a CIDR range.
func cidrHostCount() (string, lang.Function) {
	name := "cidrHostCount"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		_, network, err := net.ParseCIDR(string(str))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid CIDR '%s': %w", name, string(str), err)
		}
		ones, bits := network.Mask.Size()
		if bits == 32 {
			hostBits := bits - ones
			if hostBits <= 30 {
				count := (1 << hostBits) - 2
				if count < 0 {
					count = 0
				}
				return lang.NumberValue(float64(count)), nil
			}
			return lang.NumberValue(float64((int(1) << hostBits) - 2)), nil
		} else if bits == 128 {
			hostBits := bits - ones
			if hostBits > 50 {
				return lang.NumberValue(-1), nil
			}
			return lang.NumberValue(float64(int(1) << hostBits)), nil
		}
		return lang.NumberValue(0), nil
	}
	return name, fn
}

// cidrSubnets returns the function ip.cidrSubnets.
// Splits a CIDR range into smaller subnets.

// cidrSubnets returns the function ip.cidrSubnets.
// Splits a CIDR range into smaller subnets.
func cidrSubnets() (string, lang.Function) {
	name := "cidrSubnets"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		cidrStr, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: cidr %w", name, err)
		}
		newPrefixLen, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: prefix length %w", name, err)
		}

		_, network, err := net.ParseCIDR(string(cidrStr))
		if err != nil {
			return nil, fmt.Errorf("%s: invalid CIDR '%s': %w", name, string(cidrStr), err)
		}

		prefixLen := int(newPrefixLen)
		ones, bits := network.Mask.Size()
		if prefixLen <= ones || prefixLen > bits {
			return nil, fmt.Errorf("%s: new prefix length %d must be between %d and %d", name, prefixLen, ones+1, bits)
		}
		if bits != 32 {
			return nil, fmt.Errorf("%s: only IPv4 subnets are supported", name)
		}

		subnets := make(lang.ListValue, 0)
		subnetCount := 1 << (prefixLen - ones)
		hostSize := 1 << (32 - prefixLen)

		baseIP := ipv4ToInt(network.IP.To4())
		for i := 0; i < subnetCount; i++ {
			subnetIP := intToIPv4(baseIP + uint32(i*hostSize))
			subnet := subnetIP.String() + "/" + strconv.Itoa(prefixLen)
			subnets = append(subnets, lang.StringValue(subnet))
		}

		return subnets, nil
	}
	return name, fn
}

// expandIPv6 returns the function ip.expandIPv6.
// Expands an IPv6 address to its full form.

// expandIPv6 returns the function ip.expandIPv6.
// Expands an IPv6 address to its full form.
func expandIPv6() (string, lang.Function) {
	name := "expandIPv6"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}
		if ip.To4() != nil {
			return nil, fmt.Errorf("%s: address is IPv4, not IPv6", name)
		}
		ipv6 := ip.To16()
		result := ""
		for i := 0; i < 16; i += 2 {
			if i > 0 {
				result += ":"
			}
			result += fmt.Sprintf("%04x", int(ipv6[i])<<8+int(ipv6[i+1]))
		}
		return lang.StringValue(result), nil
	}
	return name, fn
}

// compressIPv6 returns the function ip.compressIPv6.
// Compresses an IPv6 address to its shortest form.

// compressIPv6 returns the function ip.compressIPv6.
// Compresses an IPv6 address to its shortest form.
func compressIPv6() (string, lang.Function) {
	name := "compressIPv6"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}
		if ip.To4() != nil {
			return nil, fmt.Errorf("%s: address is IPv4, not IPv6", name)
		}
		return lang.StringValue(ip.String()), nil
	}
	return name, fn
}

// ipToInt returns the function ip.IPToInt.
// Converts an IPv4 address to its integer representation.

// ipToInt returns the function ip.IPToInt.
// Converts an IPv4 address to its integer representation.
func ipToInt() (string, lang.Function) {
	name := "IPToInt"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str)).To4()
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid or non-IPv4 address '%s'", name, string(str))
		}
		return lang.NumberValue(float64(ipv4ToInt(ip))), nil
	}
	return name, fn
}

// intToIP returns the function ip.intToIP.
// Converts an integer to its IPv4 address representation.

// intToIP returns the function ip.intToIP.
// Converts an integer to its IPv4 address representation.
func intToIP() (string, lang.Function) {
	name := "intToIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ipInt := uint32(num)
		ip := intToIPv4(ipInt)
		return lang.StringValue(ip.String()), nil
	}
	return name, fn
}

// reverseIP returns the function ip.reverseIP.
// Generates the reverse DNS notation for an IP address.

// reverseIP returns the function ip.reverseIP.
// Generates the reverse DNS notation for an IP address.
func reverseIP() (string, lang.Function) {
	name := "reverseIP"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		ip := net.ParseIP(string(str))
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid IP address '%s'", name, string(str))
		}

		if ipv4 := ip.To4(); ipv4 != nil {
			return lang.StringValue(strconv.Itoa(int(ipv4[3])) + "." +
				strconv.Itoa(int(ipv4[2])) + "." +
				strconv.Itoa(int(ipv4[1])) + "." +
				strconv.Itoa(int(ipv4[0])) + ".in-addr.arpa"), nil
		} else {
			ipv6 := ip.To16()
			result := ""
			for i := 15; i >= 0; i-- {
				result += strconv.FormatInt(int64(ipv6[i]&0xf), 16) + "."
				result += strconv.FormatInt(int64(ipv6[i]>>4), 16) + "."
			}
			return lang.StringValue(result + "ip6.arpa"), nil
		}
	}
	return name, fn
}

// isRFC1918 returns the function ip.isRfc1918.
// Checks if an IPv4 address is in RFC 1918 private address space.

// isRFC1918 returns the function ip.isRfc1918.
// Checks if an IPv4 address is in RFC 1918 private address space.
func isRFC1918() (string, lang.Function) {
	name := "isRfc1918"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		str, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		ip := net.ParseIP(string(str)).To4()
		if ip == nil {
			return nil, fmt.Errorf("%s: invalid or non-IPv4 address '%s'", name, string(str))
		}

		if ip[0] == 10 {
			return lang.BoolValue(true), nil
		}
		if ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31 {
			return lang.BoolValue(true), nil
		}
		if ip[0] == 192 && ip[1] == 168 {
			return lang.BoolValue(true), nil
		}

		return lang.BoolValue(false), nil
	}
	return name, fn
}

// ipv4ToInt returns an IPv4 address as a number.
func ipv4ToInt(ip net.IP) uint32 {
	return uint32(ip[0])<<24 + uint32(ip[1])<<16 + uint32(ip[2])<<8 + uint32(ip[3])
}

// intToIPv4 returns the IPv4 address for a number.
func intToIPv4(ipInt uint32) net.IP {
	return net.IPv4(byte(ipInt>>24), byte(ipInt>>16), byte(ipInt>>8), byte(ipInt))
}

// compareIPv6 returns -1, 0 or 1 for the order of two IPv6 addresses.
func compareIPv6(a, b net.IP) int {
	for i := 0; i < 16; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

// ipFunctions lists the functions of this library.
var ipFunctions = []func() (string, lang.Function){
	isValidIP,
	isIPv4,
	isIPv6,
	isPrivateIP,
	isLoopbackIP,
	isMulticastIP,
	isLinkLocalIP,
	cidrMatch,
	cidrContains,
	ipInRange,
	cidrNetworkAddress,
	cidrBroadcastAddress,
	cidrHostCount,
	cidrSubnets,
	expandIPv6,
	compressIPv6,
	ipToInt,
	intToIP,
	reverseIP,
	isRFC1918,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range ipFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}

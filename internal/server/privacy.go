package server

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

const maskedIPGroup = "*"

func maskIPAddress(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return maskAddr(prefix.Addr()) + "/" + strconv.Itoa(prefix.Bits())
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		return maskAddr(addr)
	}
	if len(value) >= 2 && value[0] == '[' && value[len(value)-1] == ']' {
		if addr, err := netip.ParseAddr(value[1 : len(value)-1]); err == nil {
			return "[" + maskAddr(addr) + "]"
		}
	}
	return value
}

func maskAddr(addr netip.Addr) string {
	if addr.Is4In6() {
		addr = addr.Unmap()
	}
	zone := addr.Zone()
	var masked string
	if addr.Is4() {
		octets := addr.As4()
		masked = fmt.Sprintf("%d.%s.%s.%d", octets[0], maskedIPGroup, maskedIPGroup, octets[3])
	} else {
		octets := addr.As16()
		groups := make([]string, 8)
		for index := range groups {
			if index >= 2 && index <= 5 {
				groups[index] = maskedIPGroup
				continue
			}
			groups[index] = strconv.FormatUint(uint64(binary.BigEndian.Uint16(octets[index*2:index*2+2])), 16)
		}
		masked = strings.Join(groups, ":")
	}
	if zone != "" {
		masked += "%" + zone
	}
	return masked
}

func maskPublicHostname(hostname string) string {
	return maskIPAddress(hostname)
}

func maskPublicLabels(labels map[string]string) map[string]string {
	masked := make(map[string]string, len(labels))
	for key, value := range labels {
		masked[key] = maskIPAddress(value)
	}
	return masked
}

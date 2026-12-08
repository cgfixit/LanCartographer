//go:build darwin

package winutil

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// smbutilOutputLimit bounds smbutil's combined output: room for about a
// thousand share rows.
const smbutilOutputLimit = 64 << 10

// NetShareEnum enumerates the shares advertised by the host at ip via
// `/usr/bin/smbutil view -N //ip` with a five-second timeout and a 64 KiB
// output cap. -N uses the current session and does not prompt. An
// authentication failure maps to ErrAccessDenied. Other failures include the
// tool's own message.
func NetShareEnum(ctx context.Context, ip string) ([]ShareInfo1, error) {
	ctx, cancel := context.WithTimeout(ctx, shareEnumTimeout)
	defer cancel()
	path, args := smbutilViewCommand(ip)
	out, err := runBounded(ctx, smbutilOutputLimit, path, args...)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, errOutputLimit) {
			return nil, fmt.Errorf("winutil: NetShareEnum(%s): smbutil view output exceeded %d bytes: %w", ip, smbutilOutputLimit, err)
		}
		msg := strings.TrimSpace(string(out))
		lower := strings.ToLower(msg)
		if strings.Contains(lower, "authentication") ||
			strings.Contains(lower, "logon") ||
			strings.Contains(lower, "access denied") {
			return nil, ErrAccessDenied
		}
		return nil, fmt.Errorf("winutil: NetShareEnum(%s): smbutil view failed: %w: %s", ip, err, msg)
	}
	return parseSMBUtilView(string(out)), nil
}

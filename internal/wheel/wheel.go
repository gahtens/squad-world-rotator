// SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package wheel

import (
	"errors"
	"fmt"
	"os"
)

func IsFile(value any) error {
	path, ok := value.(string)
	if !ok {
		return errors.New("must be a string")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%q is not a file", path)
	}
	return nil
}

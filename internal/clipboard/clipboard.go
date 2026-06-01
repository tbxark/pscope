package clipboard

import (
	"fmt"
	"strconv"
	"strings"

	atotto "github.com/atotto/clipboard"
	"github.com/tbxark/portscope/pkg/portscope"
)

var writer func(string) error = atotto.WriteAll

func Copy(value string) error {
	if err := writer(value); err != nil {
		if strings.Contains(err.Error(), "No clipboard utilities available") {
			return fmt.Errorf("clipboard unavailable: %w", err)
		}
		return err
	}
	return nil
}

func CopyPID(pid int) error {
	return Copy(strconv.Itoa(pid))
}

func CopyPort(port int) error {
	return Copy(strconv.Itoa(port))
}

func CopyPath(path string) error {
	return Copy(path)
}

func CopyEntrySummary(e portscope.PortEntry) error {
	return Copy(e.Summary())
}

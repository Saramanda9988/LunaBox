//go:build !windows && !darwin

package updateutils

func verifyAuthenticode(filePath string) error {
	return nil
}

func verifyStagedTarget(task *Task) error {
	return nil
}

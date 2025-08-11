package ecsex

import (
	"errors"
	"strings"

	"github.com/manifoldco/promptui"
)

func promptSelect(label string, items []string) (string, error) {
	prompt := promptui.Select{
		Label: label,
		Items: items,
	}
	_, result, err := prompt.Run()
	if err != nil {
		return "", err
	}
	return result, nil
}

func promptInput(label string, defaultValue string) (string, error) {
	prompt := promptui.Prompt{
		Label:     label,
		Default:   defaultValue,
		AllowEdit: false,
		Validate: func(input string) error {
			if strings.TrimSpace(input) == "" {
				return errors.New("input cannot be empty")
			}
			return nil
		},
	}
	result, err := prompt.Run()
	if err != nil {
		return "", err
	}
	return result, nil
}

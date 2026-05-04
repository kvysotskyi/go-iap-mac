package ui

import (
	"fmt"

	"github.com/kvysotskyi/go-iap/internal/mackeychain"
)

func (a *App) saveToKeychain(service, account, password string) error {
	return mackeychain.SetGenericPassword(service, account, password)
}

func (a *App) GetPasswordFromKeychain(projectID, zone, instance, username string) (string, error) {
	account := fmt.Sprintf("%s/%s/%s/%s", projectID, zone, instance, username)
	return mackeychain.GetGenericPassword(KeychainService, account)
}

func (a *App) DeletePasswordFromKeychain(projectID, zone, instance, username string) error {
	account := fmt.Sprintf("%s/%s/%s/%s", projectID, zone, instance, username)
	return mackeychain.DeleteGenericPassword(KeychainService, account)
}

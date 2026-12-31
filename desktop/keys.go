package main

import "github.com/chris2fr/configmagic/internal/core"

// MyKeys is this computer's key for shared vaults and those the Hub has for the person.
func (a *App) MyKeys() (core.MyKeys, error) { return core.ReadMyKeys() }

// PublishDeviceKey makes this computer's keys if needed and publishes their public halves.
func (a *App) PublishDeviceKey() error { return core.PublishDeviceKey() }

// UnpublishKey takes a device's key off the account.
func (a *App) UnpublishKey(id string) error { return core.UnpublishKey(id) }

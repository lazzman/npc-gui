//go:build !darwin

package main

func setDockVisible(bool) {}

func prepareTrayPanelApp() {}

func installReopenHandler(func()) {}

func installTerminateHandler(func()) {}

func wakeMainLoopForQuit() {}

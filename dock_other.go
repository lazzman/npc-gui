//go:build !darwin

package main

func setDockVisible(bool) {}

func installReopenHandler(func()) {}

func installTerminateHandler(func()) {}

func wakeMainLoopForQuit() {}

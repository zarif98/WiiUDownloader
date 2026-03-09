//go:build !darwin

package main

func platformInhibitSleep() {}

func platformUninhibitSleep() {}

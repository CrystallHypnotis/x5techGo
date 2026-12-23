package service

import "errors"

var (
	ErrNotifyerClosed    = errors.New("Notifyer is closed")
	ErrNotifyerQueueFull = errors.New("Notifyer queue is full")
)

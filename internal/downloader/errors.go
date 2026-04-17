package downloader

import "errors"

var (
	ErrInvalidURL     = errors.New("invalid URL")
	ErrFileTooSmall   = errors.New("file too small")
	ErrNoAvailableURL = errors.New("no available download URLs")
	ErrChecksumFailed = errors.New("checksum verification failed")
	ErrServerNotSupported = errors.New("server does not support required feature")
)
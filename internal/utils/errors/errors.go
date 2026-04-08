package errors

import "errors"

var (
	InvalidAntCount      = errors.New("ERROR: invalid data format, invalid number of Ants")
	NoAntCount           = errors.New("ERROR: invalid data format, No ants found")
	StartRoomUnknown     = errors.New("ERROR: invalid data format, no start room found")
	StartRoomDuplicate   = errors.New("ERROR: invalid data format, more than one start room found")
	EndRoomUnknown       = errors.New("ERROR: invalid data format, no end room found")
	EndRoomDuplicate     = errors.New("ERROR: invalid data format, more that one end room found")
	DuplicateCoordinates = errors.New("ERROR: invalid data format, duplicate coordinates found")
	WrongCoordinates     = errors.New("ERROR: invalid data format, coordinates are not integers")
	MissingCoordinates   = errors.New("ERROR: invalid data format, coordinates not found")
	CycleRoomLink        = errors.New("ERROR: invalid data format, room linked to itself")
	WrongRoomName        = errors.New("ERROR: invalid data format, room name begins with either L or #")
	InvalidRoom          = errors.New("ERROR: invalid data format, room doesn't have 3 parts")
	DuplicateRoomName    = errors.New("ERROR: invalid data format, duplicate room names found")
	TunnelDoesNotExist   = errors.New("ERROR: invalid data format, tunnel does not exist")
	DuplicateTunnel      = errors.New("ERROR: invalid data format, duplicate tunnels found")
	InvalidTunnel        = errors.New("ERROR: invalid data format, Invalid tunnel format")
	NoValidPathFound     = errors.New("ERROR: invalid data format, no valid paths to the end were found")
	ParseFile            = errors.New("ERROR: invalid data format, file does not exist or can't be opened")
	NoPathsFound         = errors.New("ERROR: invalid data format, No valid paths found")
	FileEmpty            = errors.New("ERROR: invalid data format, File empty")
	FileMissing          = errors.New("ERROR: invalid data format, File missing")
	FileError            = errors.New("ERROR: invalid data format, Could not read file")
)

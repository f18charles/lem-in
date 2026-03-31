package error

import "errors"

var (
	InvalidAntCount      = errors.New("ERROR:invalid data format, invalid number of Ants")
	MissingAntCount      = errors.New("ERROR:invalid data format, missing number of Ants")
	StartRoomUnknown     = errors.New(" invalid data format, no start room found")
	StartRoomDuplicate   = errors.New("ERROR: invalid data format, more than one start room found")
	EndRoomUnknown       = errors.New("ERROR: invalid data format, no end room found")
	EndRoomDuplicate     = errors.New("ERROR: invalid data format, more that one end room found")
	DuplicateCoordinates = errors.New("ERROR: invalid data format, duplicate coordinates found")
	WrongCoordinates     = errors.New("ERROR: invalid data format, coordinates are not integers")
	MissingCoordinates   = errors.New("ERROR: invalid data format, coordinates not found")
	CycleRoomLink        = errors.New("ERROR: invalid data format, room linked to itself")
	WrongRoomName        = errors.New("ERROR: invalid data format, room name begins with either L or #")
	DuplicateRoomName    = errors.New("ERROR: invalid data format, duplicate room names found")
	TunnelDoesNotExist   = errors.New("ERROR: invalid data format, tunnel does not exist")
	DuplicateTunnel      = errors.New("ERROR: invalid data format, duplicate tunnels found")
	InvalidTunnel        = errors.New("ERROR: invalid data format, Invalid tunnel format")
	NoValidPathFound     = errors.New("ERROR: invalid data format, no valid paths to the end were found")
	NoFile               = errors.New("ERROR: invalid data format, file not found")
	ParseFile            = errors.New("ERROR: invalid data format, fil does not exist or can't be opened")
	EmptyFile            = errors.New("ERROR: invalid data format, file is empty")
)

package protocol

import (
	"encoding/binary"
	"errors"
	"math"
)

type JoinRequest struct {
	Nickname string
	RoomID   string
}

type JoinAccepted struct {
	PlayerID  string
	RoomID    string
	MapWidth  uint32
	MapHeight uint32
	TileSize  uint32
}

type PlayerInput struct {
	TargetX float32
	TargetY float32
	Split   bool
	Seq     uint32
}

type PlayerState struct {
	ID       string
	Nickname string
	X        float32
	Y        float32
	Mass     float32
	Color    uint32
	IsSelf   bool
	IsSplit  bool
}

type TerritoryTile struct {
	X        uint32
	Y        uint32
	OwnerID  string
	Strength float32
}

type PowerupState struct {
	ID   string
	Kind uint32
	X    float32
	Y    float32
}

type WorldUpdate struct {
	Tick      uint64
	Players   []PlayerState
	Territory []TerritoryTile
	Powerups  []PowerupState
	TotalMass float32
	CameraX   float32
	CameraY   float32
}

type LeaderboardEntry struct {
	PlayerID string
	Nickname string
	Mass     float32
	Rank     uint32
}

type LeaderboardUpdate struct {
	Entries []LeaderboardEntry
}

type ErrorMessage struct {
	Message string
}

type ClientMessage struct {
	Join  *JoinRequest
	Input *PlayerInput
}

type ServerMessage struct {
	JoinAccepted *JoinAccepted
	WorldUpdate  *WorldUpdate
	Leaderboard  *LeaderboardUpdate
	Error        *ErrorMessage
}

type writer struct {
	buf []byte
}

func (w *writer) bytes() []byte {
	return w.buf
}

func (w *writer) tag(field int, wireType int) {
	w.varint(uint64(field<<3 | wireType))
}

func (w *writer) varint(value uint64) {
	for value >= 0x80 {
		w.buf = append(w.buf, byte(value)|0x80)
		value >>= 7
	}
	w.buf = append(w.buf, byte(value))
}

func (w *writer) float32(value float32) {
	var raw [4]byte
	binary.LittleEndian.PutUint32(raw[:], math.Float32bits(value))
	w.buf = append(w.buf, raw[:]...)
}

func (w *writer) bool(value bool) {
	if value {
		w.varint(1)
		return
	}
	w.varint(0)
}

func (w *writer) string(value string) {
	w.varint(uint64(len(value)))
	w.buf = append(w.buf, value...)
}

func (w *writer) nested(field int, data []byte) {
	w.tag(field, 2)
	w.varint(uint64(len(data)))
	w.buf = append(w.buf, data...)
}

type reader struct {
	buf []byte
	pos int
}

func newReader(buf []byte) *reader {
	return &reader{buf: buf}
}

func (r *reader) eof() bool {
	return r.pos >= len(r.buf)
}

func (r *reader) tag() (field int, wireType int, err error) {
	raw, err := r.varint()
	if err != nil {
		return 0, 0, err
	}
	return int(raw >> 3), int(raw & 7), nil
}

func (r *reader) varint() (uint64, error) {
	var result uint64
	var shift uint
	for {
		if r.pos >= len(r.buf) {
			return 0, errors.New("unexpected eof")
		}
		b := r.buf[r.pos]
		r.pos++
		result |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return result, nil
		}
		shift += 7
	}
}

func (r *reader) float32() (float32, error) {
	if r.pos+4 > len(r.buf) {
		return 0, errors.New("unexpected eof")
	}
	value := math.Float32frombits(binary.LittleEndian.Uint32(r.buf[r.pos : r.pos+4]))
	r.pos += 4
	return value, nil
}

func (r *reader) bool() (bool, error) {
	value, err := r.varint()
	return value == 1, err
}

func (r *reader) string() (string, error) {
	length, err := r.varint()
	if err != nil {
		return "", err
	}
	end := r.pos + int(length)
	if end > len(r.buf) {
		return "", errors.New("unexpected eof")
	}
	value := string(r.buf[r.pos:end])
	r.pos = end
	return value, nil
}

func (r *reader) nested() (*reader, error) {
	length, err := r.varint()
	if err != nil {
		return nil, err
	}
	end := r.pos + int(length)
	if end > len(r.buf) {
		return nil, errors.New("unexpected eof")
	}
	child := newReader(r.buf[r.pos:end])
	r.pos = end
	return child, nil
}

func (r *reader) skip(wireType int) error {
	switch wireType {
	case 0:
		_, err := r.varint()
		return err
	case 2:
		length, err := r.varint()
		if err != nil {
			return err
		}
		r.pos += int(length)
		if r.pos > len(r.buf) {
			return errors.New("unexpected eof")
		}
		return nil
	case 5:
		r.pos += 4
		if r.pos > len(r.buf) {
			return errors.New("unexpected eof")
		}
		return nil
	default:
		return errors.New("unsupported wire type")
	}
}

func encodeJoinRequest(message JoinRequest) []byte {
	w := &writer{}
	w.tag(1, 2)
	w.string(message.Nickname)
	w.tag(2, 2)
	w.string(message.RoomID)
	return w.bytes()
}

func decodeJoinRequest(r *reader) (JoinRequest, error) {
	message := JoinRequest{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.Nickname, err = r.string()
		case 2:
			message.RoomID, err = r.string()
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodePlayerInput(message PlayerInput) []byte {
	w := &writer{}
	w.tag(1, 5)
	w.float32(message.TargetX)
	w.tag(2, 5)
	w.float32(message.TargetY)
	w.tag(3, 0)
	w.bool(message.Split)
	w.tag(4, 0)
	w.varint(uint64(message.Seq))
	return w.bytes()
}

func decodePlayerInput(r *reader) (PlayerInput, error) {
	message := PlayerInput{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.TargetX, err = r.float32()
		case 2:
			message.TargetY, err = r.float32()
		case 3:
			message.Split, err = r.bool()
		case 4:
			var seq uint64
			seq, err = r.varint()
			message.Seq = uint32(seq)
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodeJoinAccepted(message JoinAccepted) []byte {
	w := &writer{}
	w.tag(1, 2)
	w.string(message.PlayerID)
	w.tag(2, 2)
	w.string(message.RoomID)
	w.tag(3, 0)
	w.varint(uint64(message.MapWidth))
	w.tag(4, 0)
	w.varint(uint64(message.MapHeight))
	w.tag(5, 0)
	w.varint(uint64(message.TileSize))
	return w.bytes()
}

func decodeJoinAccepted(r *reader) (JoinAccepted, error) {
	message := JoinAccepted{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.PlayerID, err = r.string()
		case 2:
			message.RoomID, err = r.string()
		case 3:
			var value uint64
			value, err = r.varint()
			message.MapWidth = uint32(value)
		case 4:
			var value uint64
			value, err = r.varint()
			message.MapHeight = uint32(value)
		case 5:
			var value uint64
			value, err = r.varint()
			message.TileSize = uint32(value)
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodePlayerState(message PlayerState) []byte {
	w := &writer{}
	w.tag(1, 2)
	w.string(message.ID)
	w.tag(2, 2)
	w.string(message.Nickname)
	w.tag(3, 5)
	w.float32(message.X)
	w.tag(4, 5)
	w.float32(message.Y)
	w.tag(5, 5)
	w.float32(message.Mass)
	w.tag(6, 0)
	w.varint(uint64(message.Color))
	w.tag(7, 0)
	w.bool(message.IsSelf)
	w.tag(8, 0)
	w.bool(message.IsSplit)
	return w.bytes()
}

func decodePlayerState(r *reader) (PlayerState, error) {
	message := PlayerState{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.ID, err = r.string()
		case 2:
			message.Nickname, err = r.string()
		case 3:
			message.X, err = r.float32()
		case 4:
			message.Y, err = r.float32()
		case 5:
			message.Mass, err = r.float32()
		case 6:
			var value uint64
			value, err = r.varint()
			message.Color = uint32(value)
		case 7:
			message.IsSelf, err = r.bool()
		case 8:
			message.IsSplit, err = r.bool()
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodeTerritoryTile(message TerritoryTile) []byte {
	w := &writer{}
	w.tag(1, 0)
	w.varint(uint64(message.X))
	w.tag(2, 0)
	w.varint(uint64(message.Y))
	w.tag(3, 2)
	w.string(message.OwnerID)
	w.tag(4, 5)
	w.float32(message.Strength)
	return w.bytes()
}

func decodeTerritoryTile(r *reader) (TerritoryTile, error) {
	message := TerritoryTile{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			var value uint64
			value, err = r.varint()
			message.X = uint32(value)
		case 2:
			var value uint64
			value, err = r.varint()
			message.Y = uint32(value)
		case 3:
			message.OwnerID, err = r.string()
		case 4:
			message.Strength, err = r.float32()
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodePowerupState(message PowerupState) []byte {
	w := &writer{}
	w.tag(1, 2)
	w.string(message.ID)
	w.tag(2, 0)
	w.varint(uint64(message.Kind))
	w.tag(3, 5)
	w.float32(message.X)
	w.tag(4, 5)
	w.float32(message.Y)
	return w.bytes()
}

func decodePowerupState(r *reader) (PowerupState, error) {
	message := PowerupState{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.ID, err = r.string()
		case 2:
			var value uint64
			value, err = r.varint()
			message.Kind = uint32(value)
		case 3:
			message.X, err = r.float32()
		case 4:
			message.Y, err = r.float32()
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodeWorldUpdate(message WorldUpdate) []byte {
	w := &writer{}
	w.tag(1, 0)
	w.varint(message.Tick)
	for _, player := range message.Players {
		w.nested(2, encodePlayerState(player))
	}
	for _, tile := range message.Territory {
		w.nested(3, encodeTerritoryTile(tile))
	}
	for _, powerup := range message.Powerups {
		w.nested(4, encodePowerupState(powerup))
	}
	w.tag(5, 5)
	w.float32(message.TotalMass)
	w.tag(6, 5)
	w.float32(message.CameraX)
	w.tag(7, 5)
	w.float32(message.CameraY)
	return w.bytes()
}

func decodeWorldUpdate(r *reader) (WorldUpdate, error) {
	message := WorldUpdate{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.Tick, err = r.varint()
		case 2:
			var child *reader
			child, err = r.nested()
			if err == nil {
				var value PlayerState
				value, err = decodePlayerState(child)
				message.Players = append(message.Players, value)
			}
		case 3:
			var child *reader
			child, err = r.nested()
			if err == nil {
				var value TerritoryTile
				value, err = decodeTerritoryTile(child)
				message.Territory = append(message.Territory, value)
			}
		case 4:
			var child *reader
			child, err = r.nested()
			if err == nil {
				var value PowerupState
				value, err = decodePowerupState(child)
				message.Powerups = append(message.Powerups, value)
			}
		case 5:
			message.TotalMass, err = r.float32()
		case 6:
			message.CameraX, err = r.float32()
		case 7:
			message.CameraY, err = r.float32()
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodeLeaderboardEntry(message LeaderboardEntry) []byte {
	w := &writer{}
	w.tag(1, 2)
	w.string(message.PlayerID)
	w.tag(2, 2)
	w.string(message.Nickname)
	w.tag(3, 5)
	w.float32(message.Mass)
	w.tag(4, 0)
	w.varint(uint64(message.Rank))
	return w.bytes()
}

func decodeLeaderboardEntry(r *reader) (LeaderboardEntry, error) {
	message := LeaderboardEntry{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.PlayerID, err = r.string()
		case 2:
			message.Nickname, err = r.string()
		case 3:
			message.Mass, err = r.float32()
		case 4:
			var value uint64
			value, err = r.varint()
			message.Rank = uint32(value)
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodeLeaderboardUpdate(message LeaderboardUpdate) []byte {
	w := &writer{}
	for _, entry := range message.Entries {
		w.nested(1, encodeLeaderboardEntry(entry))
	}
	return w.bytes()
}

func decodeLeaderboardUpdate(r *reader) (LeaderboardUpdate, error) {
	message := LeaderboardUpdate{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			var child *reader
			child, err = r.nested()
			if err == nil {
				var entry LeaderboardEntry
				entry, err = decodeLeaderboardEntry(child)
				message.Entries = append(message.Entries, entry)
			}
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func encodeErrorMessage(message ErrorMessage) []byte {
	w := &writer{}
	w.tag(1, 2)
	w.string(message.Message)
	return w.bytes()
}

func decodeErrorMessage(r *reader) (ErrorMessage, error) {
	message := ErrorMessage{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			message.Message, err = r.string()
		default:
			err = r.skip(wireType)
		}
		if err != nil {
			return message, err
		}
	}
	return message, nil
}

func EncodeClientMessage(message ClientMessage) []byte {
	w := &writer{}
	if message.Join != nil {
		w.nested(1, encodeJoinRequest(*message.Join))
	}
	if message.Input != nil {
		w.nested(2, encodePlayerInput(*message.Input))
	}
	return w.bytes()
}

func DecodeClientMessage(data []byte) (ClientMessage, error) {
	r := newReader(data)
	message := ClientMessage{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			child, err := r.nested()
			if err != nil {
				return message, err
			}
			value, err := decodeJoinRequest(child)
			if err != nil {
				return message, err
			}
			message.Join = &value
		case 2:
			child, err := r.nested()
			if err != nil {
				return message, err
			}
			value, err := decodePlayerInput(child)
			if err != nil {
				return message, err
			}
			message.Input = &value
		default:
			if err := r.skip(wireType); err != nil {
				return message, err
			}
		}
	}
	return message, nil
}

func EncodeServerMessage(message ServerMessage) []byte {
	w := &writer{}
	switch {
	case message.JoinAccepted != nil:
		w.nested(1, encodeJoinAccepted(*message.JoinAccepted))
	case message.WorldUpdate != nil:
		w.nested(2, encodeWorldUpdate(*message.WorldUpdate))
	case message.Leaderboard != nil:
		w.nested(3, encodeLeaderboardUpdate(*message.Leaderboard))
	case message.Error != nil:
		w.nested(4, encodeErrorMessage(*message.Error))
	}
	return w.bytes()
}

func DecodeServerMessage(data []byte) (ServerMessage, error) {
	r := newReader(data)
	message := ServerMessage{}
	for !r.eof() {
		field, wireType, err := r.tag()
		if err != nil {
			return message, err
		}
		switch field {
		case 1:
			child, err := r.nested()
			if err != nil {
				return message, err
			}
			value, err := decodeJoinAccepted(child)
			if err != nil {
				return message, err
			}
			message.JoinAccepted = &value
		case 2:
			child, err := r.nested()
			if err != nil {
				return message, err
			}
			value, err := decodeWorldUpdate(child)
			if err != nil {
				return message, err
			}
			message.WorldUpdate = &value
		case 3:
			child, err := r.nested()
			if err != nil {
				return message, err
			}
			value, err := decodeLeaderboardUpdate(child)
			if err != nil {
				return message, err
			}
			message.Leaderboard = &value
		case 4:
			child, err := r.nested()
			if err != nil {
				return message, err
			}
			value, err := decodeErrorMessage(child)
			if err != nil {
				return message, err
			}
			message.Error = &value
		default:
			if err := r.skip(wireType); err != nil {
				return message, err
			}
		}
	}
	return message, nil
}

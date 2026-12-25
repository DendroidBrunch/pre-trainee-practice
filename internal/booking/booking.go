package booking

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrNotFound  = errors.New("booking: not found")
	ErrConflict  = errors.New("booking: slot conflict")
	ErrInvalid   = errors.New("booking: invalid argument")
	ErrCancelled = errors.New("booking: already cancelled")
)

type Room struct {
	ID   string
	Name string
}

type Reservation struct {
	ID        string
	RoomID    string
	Start     int // inclusive
	End       int // exclusive
	Cancelled bool
}

type Service struct {
	roomNames    map[string]string
	reservations map[string][]Reservation
	resId        int
}

func NewService() *Service {
	return &Service{roomNames: make(map[string]string), reservations: make(map[string][]Reservation)}
}

func (s *Service) AddRoom(id, name string) error {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	if id == "" {
		return fmt.Errorf("empty id: %w", ErrInvalid)
	}
	if name == "" {
		return fmt.Errorf("empty name: %w", ErrInvalid)
	}
	if _, ok := s.roomNames[id]; ok {
		return fmt.Errorf("duplicate id %s: %w", id, ErrInvalid)
	}
	s.roomNames[id] = name
	s.reservations[id] = make([]Reservation, 0)
	return nil
}

func (s *Service) Book(roomID string, start, end int) (Reservation, error) {
	roomID = strings.TrimSpace(roomID)
	if _, ok := s.roomNames[roomID]; !ok {
		return Reservation{}, fmt.Errorf("missing room %s: %w", roomID, ErrNotFound)
	}
	if !(0 <= start && start < end && end <= 24) {
		return Reservation{}, fmt.Errorf("invalid slot {start %d, end %d}: %w", start, end, ErrInvalid)
	}
	for _, r := range s.reservations[roomID] {
		if r.Cancelled {
			continue
		}
		if r.Start >= end || r.End <= start {
			continue
		}
		return Reservation{}, fmt.Errorf("new slot {%d, %d} overlaps with {%d, %d}: %w", start, end, r.Start, r.End, ErrConflict)
	}
	res := Reservation{
		ID:     "r" + strconv.Itoa(s.resId),
		RoomID: roomID,
		Start:  start,
		End:    end}
	s.reservations[roomID] = append(s.reservations[roomID], res)
	return res, nil
}

func (s *Service) Cancel(reservationID string) error {
	reservationID = strings.TrimSpace(reservationID)
	for _, reservations := range s.reservations {
		for i := range reservations {
			if reservationID == reservations[i].ID {
				if reservations[i].Cancelled {
					return fmt.Errorf("reservation id %s: %w", reservationID, ErrCancelled)
				}
				reservations[i].Cancelled = true
				return nil
			}
		}
	}
	return fmt.Errorf("reservation id %s: %w", reservationID, ErrNotFound)
}

func (s *Service) Get(reservationID string) (Reservation, error) {
	for _, reservations := range s.reservations {
		for i := range reservations {
			if reservationID == reservations[i].ID {
				return reservations[i], nil
			}
		}
	}
	return Reservation{}, fmt.Errorf("reservation id %s: %w", reservationID, ErrNotFound)
}

func (s *Service) ListRoom(roomID string) ([]Reservation, error) {
	roomID = strings.TrimSpace(roomID)
	if _, ok := s.roomNames[roomID]; !ok {
		return []Reservation{}, fmt.Errorf("missing room %s: %w", roomID, ErrNotFound)
	}
	return s.reservations[roomID], nil
}

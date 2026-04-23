package memory

import (
	"time"
	"fmt"

	"github.com/dmaksky/passy/internal/model"
	"github.com/dmaksky/passy/internal/errors"
)

const (
	readRequest = iota
	createRequest
)

type response struct {
	secret *model.Secret
	err error
}

type request struct {
	requestType int
	now time.Time
	secret *model.Secret
	token string
	response chan *response
}

type MemoryStorage struct {
	entries map[string]*model.Secret
	requests chan *request
	done chan struct{}
	shutdown chan struct{}
}

func NewMemoryStorage() *MemoryStorage {
	s := &MemoryStorage{
		entries: make(map[string]*model.Secret),
		requests: make(chan *request),
		shutdown: make(chan struct{}),
		done: make(chan struct{}),
	}

	go s.server()

	return s
}

func (s *MemoryStorage) server() {
Loop:
	for {
		select {
		case <-s.shutdown:
			break Loop
		case req := <- s.requests:
			sec, ok := s.entries[req.token]

			var resp *response
			switch req.requestType {

			case readRequest:
				switch {
					case !ok:
						resp = &response{nil, errors.ErrNotFound}
					case sec.Expired(req.now):
						resp = &response{nil, errors.ErrExpired}
						delete(s.entries, req.token)
					case sec.Viewed:
						resp = &response{nil, errors.ErrAlreadyViewed}
					default:
						sec.Viewed = true
						s.entries[req.token] = sec
						resp = &response{sec, nil}
				}

			case createRequest:
				if _, ok := s.entries[req.token]; ok {
					resp = &response{nil, errors.ErrTokenAlreadyExists}
				} else {
					s.entries[req.token] = req.secret
					resp = &response{nil, nil}
				}
			}
			req.response <- resp
		}
	}

	close(s.done)
}

func (s *MemoryStorage) SaveSecret(secret *model.Secret) error {
	req := &request{
		requestType: createRequest,
		token: secret.Token,
		secret: secret,
		now: time.Now().UTC(),
		response: make(chan *response, 1),
	}

	select {
	case <-s.shutdown:
		return fmt.Errorf("storage closed")
	case s.requests <- req:
	}

	resp := <- req.response
	return resp.err
}

func (s *MemoryStorage) ConsumeByToken(token string, now time.Time) (*model.Secret, error) {
	req := &request{
		requestType: readRequest,
		token: token,
		secret: nil,
		response: make(chan *response, 1),
		now: now,
	}

	select {
	case <-s.shutdown:
		return nil, fmt.Errorf("storage closed")
	case s.requests <- req:
	}

	resp := <- req.response
	return resp.secret, resp.err
}

func (s *MemoryStorage) Close() {
	select {
	case <- s.shutdown:
		return
	default:
	}

	close(s.shutdown)
	<-s.done
}

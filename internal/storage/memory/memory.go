package memory

import (
	"time"
	"errors"

	"github.com/dmaksky/passy/internal/secret"
)

const (
	readRequest = iota
	createRequest
)

var ErrClosed = errors.New("storage closed")

type response struct {
	secret *secret.Secret
	err error
}

type request struct {
	requestType int
	now time.Time
	secret *secret.Secret
	token string
	response chan *response
}

type Storage struct {
	entries map[string]*secret.Secret
	requests chan *request
	done chan struct{}
	shutdown chan struct{}
}

func NewStorage() *Storage {
	s := &Storage{
		entries: make(map[string]*secret.Secret),
		requests: make(chan *request),
		shutdown: make(chan struct{}),
		done: make(chan struct{}),
	}

	go s.server()

	return s
}

func (s *Storage) server() {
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
						resp = &response{nil, secret.ErrNotFound}
					case sec.Expired(req.now):
						resp = &response{nil, secret.ErrExpired}
						delete(s.entries, req.token)
					case sec.Viewed:
						resp = &response{nil, secret.ErrAlreadyViewed}
					default:
						sec.Viewed = true
						s.entries[req.token] = sec
						resp = &response{sec, nil}
				}

			case createRequest:
				s.entries[req.token] = req.secret
				resp = &response{nil, nil}

			}
			go deliver(resp, req.response)
		}
	}

	close(s.done)
}

func deliver(resp *response, ch chan *response) {
	ch <- resp
}

func (s *Storage) Save(secret *secret.Secret) error {
	req := &request{
		requestType: createRequest,
		token: secret.Token,
		secret: secret,
		now: time.Now().UTC(),
		response: make(chan *response),
	}

	select {
	case <-s.shutdown:
		return ErrClosed
	case s.requests <- req:
	}

	_ = <- req.response
	return nil
}

func (s *Storage) ConsumeByToken(token string, now time.Time) (*secret.Secret, error) {
	req := &request{
		requestType: readRequest,
		token: token,
		secret: nil,
		response: make(chan *response),
		now: now,
	}

	select {
	case <-s.shutdown:
		return nil, ErrClosed
	case s.requests <- req:
	}

	resp := <- req.response
	return resp.secret, resp.err
}

func (s *Storage) Close() {
	select {
	case <- s.shutdown:
		return
	default:
	}

	close(s.shutdown)
	<-s.done
}

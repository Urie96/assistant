package streams

import "io"

type Stream[T any] interface {
	Recv() (T, error)
}

func FromReader(r io.Reader, readAtLeast int) Stream[[]byte] {
	return &readerStream{
		r:           r,
		buf:         make([]byte, max(readAtLeast*2, 1024)),
		readAtLeast: readAtLeast,
	}
}

type readerStream struct {
	r           io.Reader
	buf         []byte
	readAtLeast int
}

func (r *readerStream) Recv() ([]byte, error) {
	var n int
	var err error
	if r.readAtLeast == 0 {
		n, err = r.r.Read(r.buf)
	} else {
		n, err = io.ReadAtLeast(r.r, r.buf, r.readAtLeast)
	}
	if n > 0 {
		return r.buf[:n], nil
	}
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		return nil, io.EOF
	}
	return nil, err
}

func Consume[T any](s Stream[T], f func(T) error) error {
	for {
		v, err := s.Recv()
		if err != nil {
			if err == io.EOF {
				return nil
			} else {
				return err
			}
		}
		if err := f(v); err != nil {
			return err
		}
	}
}

func FromFunc[T any](f func() (T, error)) Stream[T] {
	return &funcStream[T]{
		f: f,
	}
}

type funcStream[T any] struct {
	f func() (T, error)
}

func (f *funcStream[T]) Recv() (T, error) {
	return f.f()
}

func OnEOF[T any](s Stream[T], f func() error) Stream[T] {
	return &onEOFStream[T]{
		s:     s,
		onEOF: f,
	}
}

type onEOFStream[T any] struct {
	s     Stream[T]
	onEOF func() error
}

func (o *onEOFStream[T]) Recv() (T, error) {
	v, err := o.s.Recv()
	if err != nil {
		if err == io.EOF {
			if err := o.onEOF(); err != nil {
				return v, err
			}
			return v, io.EOF
		}
		return v, err
	}
	return v, nil
}

func Map[T any, U any](s Stream[T], f func(T) U) Stream[U] {
	return &mapStream[T, U]{
		s: s,
		f: f,
	}
}

type mapStream[T any, U any] struct {
	s Stream[T]
	f func(T) U
}

func zeroValue[T any]() T {
	var v T
	return v
}

func (m *mapStream[T, U]) Recv() (U, error) {
	v, err := m.s.Recv()
	if err != nil {
		return zeroValue[U](), err
	}
	return m.f(v), nil
}

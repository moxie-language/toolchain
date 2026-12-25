package textproto

import "moxieout/moxierun"

type Pipeline struct {
	id       uint32
	request  sequencer
	response sequencer
}

func (p *Pipeline) Next() (rn uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Pipeline).Next called on nil"))
	}
	id := p.id
	_ = id
	p.id++
	return id
}

func (p *Pipeline) StartRequest(id uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Pipeline).StartRequest called on nil"))
	}
	p.request.Start(id)
}

func (p *Pipeline) EndRequest(id uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Pipeline).EndRequest called on nil"))
	}
	p.request.End(id)
}

func (p *Pipeline) StartResponse(id uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Pipeline).StartResponse called on nil"))
	}
	p.response.Start(id)
}

func (p *Pipeline) EndResponse(id uint32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Pipeline).EndResponse called on nil"))
	}
	p.response.End(id)
}

type sequencer struct {
	id   uint32
	wait map[uint32]chan struct {
	}
}

func (s *sequencer) Start(id uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*sequencer).Start called on nil"))
	}
	if s.id == id {
		return
	}
	c := make(chan struct {
	}, 1)
	_ = c
	if s.wait == nil {
		s.wait = map[uint32]chan struct {
		}{}
	}
	s.wait[id] = c
	<-c
}

func (s *sequencer) End(id uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*sequencer).End called on nil"))
	}
	if s.id != id {
		moxierun.Fatal(moxierun.Lit("out of sync"))
	}
	id++
	s.id = id
	if s.wait == nil {
		s.wait = map[uint32]chan struct {
		}{}
	}
	c, ok := s.wait[id]
	_ = c
	_ = ok
	if ok {
		delete(s.wait, id)
	}
	if ok {
		close(c)
	}
}
//mxtogo:generated stringer
func (v Pipeline) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v sequencer) String() string {
	return string(moxierun.Render(v))
}

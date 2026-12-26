package transport

import (
	"context"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"

	raftpb "raftkv/proto"
)

// Handler nanti diimplementasi oleh node Raft
type Handler interface {
	HandleVote(*raftpb.VoteRequest) *raftpb.VoteResponse
	HandleAppend(*raftpb.AppendRequest) *raftpb.AppendResponse
}

type server struct {
	raftpb.UnimplementedRaftServer
	h Handler
}

func (s *server) RequestVote(_ context.Context, req *raftpb.VoteRequest) (*raftpb.VoteResponse, error) {
	return s.h.HandleVote(req), nil
}

func (s *server) AppendEntries(_ context.Context, req *raftpb.AppendRequest) (*raftpb.AppendResponse, error) {
	return s.h.HandleAppend(req), nil
}

func Serve(lis net.Listener, h Handler) *grpc.Server {
	gs := grpc.NewServer()
	raftpb.RegisterRaftServer(gs, &server{h: h})
	go gs.Serve(lis)
	return gs
}

type Peer struct {
	conn *grpc.ClientConn
	c    raftpb.RaftClient
}

func Dial(addr string) (*Peer, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithConnectParams(grpc.ConnectParams{Backoff: backoff.Config{BaseDelay: 100 * time.Millisecond, Multiplier: 1.6, MaxDelay: time.Second}, MinConnectTimeout: time.Second}))
	if err != nil {
		return nil, err
	}
	return &Peer{conn: conn, c: raftpb.NewRaftClient(conn)}, nil
}

func (p *Peer) RequestVote(req *raftpb.VoteRequest) (*raftpb.VoteResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return p.c.RequestVote(ctx, req)
}

func (p *Peer) AppendEntries(req *raftpb.AppendRequest) (*raftpb.AppendResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return p.c.AppendEntries(ctx, req)
}

func (p *Peer) Close() error { return p.conn.Close() }

// 由 protoc-gen-go-grpc 生成的代码。请勿编辑。
// 版本：
// - protoc-gen-go-grpc v1.6.2
// - protoc             v6.33.0
// 源文件：dating/game/v1/game.proto

package gamev1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// 这是编译期断言，用于确保本生成文件
// 与所编译的 grpc 包兼容。
// 需要 gRPC-Go v1.64.0 或更高版本。
const _ = grpc.SupportPackageIsVersion9

const (
	GameService_CreateRoom_FullMethodName   = "/dating.game.v1.GameService/CreateRoom"
	GameService_SubmitAnswer_FullMethodName = "/dating.game.v1.GameService/SubmitAnswer"
	GameService_GetRoom_FullMethodName      = "/dating.game.v1.GameService/GetRoom"
)

// GameServiceClient 是 GameService 服务的客户端 API。
//
// 关于 ctx 的使用以及关闭或结束流式 RPC 的语义，请参阅 https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream。
type GameServiceClient interface {
	CreateRoom(ctx context.Context, in *CreateRoomRequest, opts ...grpc.CallOption) (*RoomView, error)
	SubmitAnswer(ctx context.Context, in *SubmitAnswerRequest, opts ...grpc.CallOption) (*RoomView, error)
	GetRoom(ctx context.Context, in *GetRoomRequest, opts ...grpc.CallOption) (*RoomView, error)
}

type gameServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewGameServiceClient(cc grpc.ClientConnInterface) GameServiceClient {
	return &gameServiceClient{cc}
}

func (c *gameServiceClient) CreateRoom(ctx context.Context, in *CreateRoomRequest, opts ...grpc.CallOption) (*RoomView, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RoomView)
	err := c.cc.Invoke(ctx, GameService_CreateRoom_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *gameServiceClient) SubmitAnswer(ctx context.Context, in *SubmitAnswerRequest, opts ...grpc.CallOption) (*RoomView, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RoomView)
	err := c.cc.Invoke(ctx, GameService_SubmitAnswer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *gameServiceClient) GetRoom(ctx context.Context, in *GetRoomRequest, opts ...grpc.CallOption) (*RoomView, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RoomView)
	err := c.cc.Invoke(ctx, GameService_GetRoom_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GameServiceServer 是 GameService 服务的服务端 API。
// 所有实现都必须嵌入 UnimplementedGameServiceServer，
// 以保持前向兼容。
type GameServiceServer interface {
	CreateRoom(context.Context, *CreateRoomRequest) (*RoomView, error)
	SubmitAnswer(context.Context, *SubmitAnswerRequest) (*RoomView, error)
	GetRoom(context.Context, *GetRoomRequest) (*RoomView, error)
	mustEmbedUnimplementedGameServiceServer()
}

// UnimplementedGameServiceServer 必须被嵌入，
// 才能得到前向兼容的实现。
//
// 注意：应按值嵌入，不要按指针嵌入，以免方法调用时
// 发生空指针解引用。
type UnimplementedGameServiceServer struct{}

func (UnimplementedGameServiceServer) CreateRoom(context.Context, *CreateRoomRequest) (*RoomView, error) {
	return nil, status.Error(codes.Unimplemented, "method CreateRoom not implemented")
}
func (UnimplementedGameServiceServer) SubmitAnswer(context.Context, *SubmitAnswerRequest) (*RoomView, error) {
	return nil, status.Error(codes.Unimplemented, "method SubmitAnswer not implemented")
}
func (UnimplementedGameServiceServer) GetRoom(context.Context, *GetRoomRequest) (*RoomView, error) {
	return nil, status.Error(codes.Unimplemented, "method GetRoom not implemented")
}
func (UnimplementedGameServiceServer) mustEmbedUnimplementedGameServiceServer() {}
func (UnimplementedGameServiceServer) testEmbeddedByValue()                     {}

// 可以嵌入 UnsafeGameServiceServer，以放弃该服务的前向兼容。
// 不建议使用此接口。向 GameServiceServer 新增方法
// 会导致编译错误。
type UnsafeGameServiceServer interface {
	mustEmbedUnimplementedGameServiceServer()
}

func RegisterGameServiceServer(s grpc.ServiceRegistrar, srv GameServiceServer) {
	// 如果下面的调用发生 panic，说明 UnimplementedGameServiceServer
	// 是按指针嵌入且为 nil。调用未实现的方法就会 panic，
	// 因此在初始化时做此检查，
	// 避免以后因 I/O 在运行时才暴露。
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&GameService_ServiceDesc, srv)
}

func _GameService_CreateRoom_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateRoomRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(GameServiceServer).CreateRoom(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: GameService_CreateRoom_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(GameServiceServer).CreateRoom(ctx, req.(*CreateRoomRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _GameService_SubmitAnswer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmitAnswerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(GameServiceServer).SubmitAnswer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: GameService_SubmitAnswer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(GameServiceServer).SubmitAnswer(ctx, req.(*SubmitAnswerRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _GameService_GetRoom_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetRoomRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(GameServiceServer).GetRoom(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: GameService_GetRoom_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(GameServiceServer).GetRoom(ctx, req.(*GetRoomRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// GameService_ServiceDesc 是 GameService 服务的 grpc.ServiceDesc。
// 它只供直接传给 grpc.RegisterService，
// 不要内省或修改（即使是副本也不要）。
var GameService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "dating.game.v1.GameService",
	HandlerType: (*GameServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CreateRoom",
			Handler:    _GameService_CreateRoom_Handler,
		},
		{
			MethodName: "SubmitAnswer",
			Handler:    _GameService_SubmitAnswer_Handler,
		},
		{
			MethodName: "GetRoom",
			Handler:    _GameService_GetRoom_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "dating/game/v1/game.proto",
}

// 由 protoc-gen-go-grpc 生成的代码。请勿编辑。
// 版本：
// - protoc-gen-go-grpc v1.6.2
// - protoc             v6.33.0
// 源文件：dating/discovery/v1/discovery.proto

package discoveryv1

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
	DiscoveryService_ListCandidates_FullMethodName = "/dating.discovery.v1.DiscoveryService/ListCandidates"
)

// DiscoveryServiceClient 是 DiscoveryService 服务的客户端 API。
//
// 关于 ctx 的使用以及关闭或结束流式 RPC 的语义，请参阅 https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream。
type DiscoveryServiceClient interface {
	ListCandidates(ctx context.Context, in *ListCandidatesRequest, opts ...grpc.CallOption) (*ListCandidatesResponse, error)
}

type discoveryServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewDiscoveryServiceClient(cc grpc.ClientConnInterface) DiscoveryServiceClient {
	return &discoveryServiceClient{cc}
}

func (c *discoveryServiceClient) ListCandidates(ctx context.Context, in *ListCandidatesRequest, opts ...grpc.CallOption) (*ListCandidatesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListCandidatesResponse)
	err := c.cc.Invoke(ctx, DiscoveryService_ListCandidates_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DiscoveryServiceServer 是 DiscoveryService 服务的服务端 API。
// 所有实现都必须嵌入 UnimplementedDiscoveryServiceServer，
// 以保持前向兼容。
type DiscoveryServiceServer interface {
	ListCandidates(context.Context, *ListCandidatesRequest) (*ListCandidatesResponse, error)
	mustEmbedUnimplementedDiscoveryServiceServer()
}

// UnimplementedDiscoveryServiceServer 必须被嵌入，
// 才能得到前向兼容的实现。
//
// 注意：应按值嵌入，不要按指针嵌入，以免方法调用时
// 发生空指针解引用。
type UnimplementedDiscoveryServiceServer struct{}

func (UnimplementedDiscoveryServiceServer) ListCandidates(context.Context, *ListCandidatesRequest) (*ListCandidatesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListCandidates not implemented")
}
func (UnimplementedDiscoveryServiceServer) mustEmbedUnimplementedDiscoveryServiceServer() {}
func (UnimplementedDiscoveryServiceServer) testEmbeddedByValue()                          {}

// 可以嵌入 UnsafeDiscoveryServiceServer，以放弃该服务的前向兼容。
// 不建议使用此接口。向 DiscoveryServiceServer 新增方法
// 会导致编译错误。
type UnsafeDiscoveryServiceServer interface {
	mustEmbedUnimplementedDiscoveryServiceServer()
}

func RegisterDiscoveryServiceServer(s grpc.ServiceRegistrar, srv DiscoveryServiceServer) {
	// 如果下面的调用发生 panic，说明 UnimplementedDiscoveryServiceServer
	// 是按指针嵌入且为 nil。调用未实现的方法就会 panic，
	// 因此在初始化时做此检查，
	// 避免以后因 I/O 在运行时才暴露。
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&DiscoveryService_ServiceDesc, srv)
}

func _DiscoveryService_ListCandidates_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListCandidatesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DiscoveryServiceServer).ListCandidates(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: DiscoveryService_ListCandidates_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DiscoveryServiceServer).ListCandidates(ctx, req.(*ListCandidatesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// DiscoveryService_ServiceDesc 是 DiscoveryService 服务的 grpc.ServiceDesc。
// 它只供直接传给 grpc.RegisterService，
// 不要内省或修改（即使是副本也不要）。
var DiscoveryService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "dating.discovery.v1.DiscoveryService",
	HandlerType: (*DiscoveryServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ListCandidates",
			Handler:    _DiscoveryService_ListCandidates_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "dating/discovery/v1/discovery.proto",
}

// 由 protoc-gen-go-grpc 生成的代码。请勿编辑。
// 版本：
// - protoc-gen-go-grpc v1.6.2
// - protoc             v6.33.0
// 源文件：dating/verification/v1/verification.proto

package verificationv1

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
	VerificationService_StartVerification_FullMethodName = "/dating.verification.v1.VerificationService/StartVerification"
	VerificationService_GetVerification_FullMethodName   = "/dating.verification.v1.VerificationService/GetVerification"
)

// VerificationServiceClient 是 VerificationService 服务的客户端 API。
//
// 关于 ctx 的使用以及关闭或结束流式 RPC 的语义，请参阅 https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream。
type VerificationServiceClient interface {
	StartVerification(ctx context.Context, in *StartVerificationRequest, opts ...grpc.CallOption) (*Verification, error)
	GetVerification(ctx context.Context, in *GetVerificationRequest, opts ...grpc.CallOption) (*Verification, error)
}

type verificationServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewVerificationServiceClient(cc grpc.ClientConnInterface) VerificationServiceClient {
	return &verificationServiceClient{cc}
}

func (c *verificationServiceClient) StartVerification(ctx context.Context, in *StartVerificationRequest, opts ...grpc.CallOption) (*Verification, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Verification)
	err := c.cc.Invoke(ctx, VerificationService_StartVerification_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *verificationServiceClient) GetVerification(ctx context.Context, in *GetVerificationRequest, opts ...grpc.CallOption) (*Verification, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(Verification)
	err := c.cc.Invoke(ctx, VerificationService_GetVerification_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// VerificationServiceServer 是 VerificationService 服务的服务端 API。
// 所有实现都必须嵌入 UnimplementedVerificationServiceServer，
// 以保持前向兼容。
type VerificationServiceServer interface {
	StartVerification(context.Context, *StartVerificationRequest) (*Verification, error)
	GetVerification(context.Context, *GetVerificationRequest) (*Verification, error)
	mustEmbedUnimplementedVerificationServiceServer()
}

// UnimplementedVerificationServiceServer 必须被嵌入，
// 才能得到前向兼容的实现。
//
// 注意：应按值嵌入，不要按指针嵌入，以免方法调用时
// 发生空指针解引用。
type UnimplementedVerificationServiceServer struct{}

func (UnimplementedVerificationServiceServer) StartVerification(context.Context, *StartVerificationRequest) (*Verification, error) {
	return nil, status.Error(codes.Unimplemented, "method StartVerification not implemented")
}
func (UnimplementedVerificationServiceServer) GetVerification(context.Context, *GetVerificationRequest) (*Verification, error) {
	return nil, status.Error(codes.Unimplemented, "method GetVerification not implemented")
}
func (UnimplementedVerificationServiceServer) mustEmbedUnimplementedVerificationServiceServer() {}
func (UnimplementedVerificationServiceServer) testEmbeddedByValue()                             {}

// 可以嵌入 UnsafeVerificationServiceServer，以放弃该服务的前向兼容。
// 不建议使用此接口。向 VerificationServiceServer 新增方法
// 会导致编译错误。
type UnsafeVerificationServiceServer interface {
	mustEmbedUnimplementedVerificationServiceServer()
}

func RegisterVerificationServiceServer(s grpc.ServiceRegistrar, srv VerificationServiceServer) {
	// 如果下面的调用发生 panic，说明 UnimplementedVerificationServiceServer
	// 是按指针嵌入且为 nil。调用未实现的方法就会 panic，
	// 因此在初始化时做此检查，
	// 避免以后因 I/O 在运行时才暴露。
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&VerificationService_ServiceDesc, srv)
}

func _VerificationService_StartVerification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(StartVerificationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VerificationServiceServer).StartVerification(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: VerificationService_StartVerification_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VerificationServiceServer).StartVerification(ctx, req.(*StartVerificationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _VerificationService_GetVerification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetVerificationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(VerificationServiceServer).GetVerification(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: VerificationService_GetVerification_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(VerificationServiceServer).GetVerification(ctx, req.(*GetVerificationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// VerificationService_ServiceDesc 是 VerificationService 服务的 grpc.ServiceDesc。
// 它只供直接传给 grpc.RegisterService，
// 不要内省或修改（即使是副本也不要）。
var VerificationService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "dating.verification.v1.VerificationService",
	HandlerType: (*VerificationServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "StartVerification",
			Handler:    _VerificationService_StartVerification_Handler,
		},
		{
			MethodName: "GetVerification",
			Handler:    _VerificationService_GetVerification_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "dating/verification/v1/verification.proto",
}

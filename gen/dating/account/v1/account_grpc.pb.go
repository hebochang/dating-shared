// 由 protoc-gen-go-grpc 生成的代码。请勿编辑。
// 版本：
// - protoc-gen-go-grpc v1.6.2
// - protoc             v6.33.0
// 源文件：dating/account/v1/account.proto

package accountv1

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
	AccountService_SendCode_FullMethodName         = "/dating.account.v1.AccountService/SendCode"
	AccountService_Login_FullMethodName            = "/dating.account.v1.AccountService/Login"
	AccountService_RefreshSession_FullMethodName   = "/dating.account.v1.AccountService/RefreshSession"
	AccountService_RegisterPassword_FullMethodName = "/dating.account.v1.AccountService/RegisterPassword"
	AccountService_LoginPassword_FullMethodName    = "/dating.account.v1.AccountService/LoginPassword"
)

// AccountServiceClient 是 AccountService 服务的客户端 API。
//
// 关于 ctx 的使用以及关闭或结束流式 RPC 的语义，请参阅 https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream。
type AccountServiceClient interface {
	// 已弃用：请勿使用。
	// 为兼容 gRPC 而保留。公开 API 支持微信登录。
	SendCode(ctx context.Context, in *SendCodeRequest, opts ...grpc.CallOption) (*SendCodeResponse, error)
	// 用微信移动端 SDK 授权码换取登录态，并在首次登录时注册账号。
	Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*LoginResponse, error)
	// 轮换应用刷新令牌，并签发新的访问令牌。
	RefreshSession(ctx context.Context, in *RefreshSessionRequest, opts ...grpc.CallOption) (*LoginResponse, error)
	// 使用用户名和密码创建账号，并签发登录令牌。
	RegisterPassword(ctx context.Context, in *PasswordRequest, opts ...grpc.CallOption) (*LoginResponse, error)
	// 校验用户名和密码并签发登录令牌。
	LoginPassword(ctx context.Context, in *PasswordRequest, opts ...grpc.CallOption) (*LoginResponse, error)
}

type accountServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewAccountServiceClient(cc grpc.ClientConnInterface) AccountServiceClient {
	return &accountServiceClient{cc}
}

// 已弃用：请勿使用。
func (c *accountServiceClient) SendCode(ctx context.Context, in *SendCodeRequest, opts ...grpc.CallOption) (*SendCodeResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendCodeResponse)
	err := c.cc.Invoke(ctx, AccountService_SendCode_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *accountServiceClient) Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(LoginResponse)
	err := c.cc.Invoke(ctx, AccountService_Login_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *accountServiceClient) RefreshSession(ctx context.Context, in *RefreshSessionRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(LoginResponse)
	err := c.cc.Invoke(ctx, AccountService_RefreshSession_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *accountServiceClient) RegisterPassword(ctx context.Context, in *PasswordRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(LoginResponse)
	err := c.cc.Invoke(ctx, AccountService_RegisterPassword_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *accountServiceClient) LoginPassword(ctx context.Context, in *PasswordRequest, opts ...grpc.CallOption) (*LoginResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(LoginResponse)
	err := c.cc.Invoke(ctx, AccountService_LoginPassword_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// AccountServiceServer 是 AccountService 服务的服务端 API。
// 所有实现都必须嵌入 UnimplementedAccountServiceServer，
// 以保持前向兼容。
type AccountServiceServer interface {
	// 已弃用：请勿使用。
	// 为兼容 gRPC 而保留。公开 API 支持微信登录。
	SendCode(context.Context, *SendCodeRequest) (*SendCodeResponse, error)
	// 用微信移动端 SDK 授权码换取登录态，并在首次登录时注册账号。
	Login(context.Context, *LoginRequest) (*LoginResponse, error)
	// 轮换应用刷新令牌，并签发新的访问令牌。
	RefreshSession(context.Context, *RefreshSessionRequest) (*LoginResponse, error)
	// 使用用户名和密码创建账号，并签发登录令牌。
	RegisterPassword(context.Context, *PasswordRequest) (*LoginResponse, error)
	// 校验用户名和密码并签发登录令牌。
	LoginPassword(context.Context, *PasswordRequest) (*LoginResponse, error)
	mustEmbedUnimplementedAccountServiceServer()
}

// UnimplementedAccountServiceServer 必须被嵌入，
// 才能得到前向兼容的实现。
//
// 注意：应按值嵌入，不要按指针嵌入，以免方法调用时
// 发生空指针解引用。
type UnimplementedAccountServiceServer struct{}

func (UnimplementedAccountServiceServer) SendCode(context.Context, *SendCodeRequest) (*SendCodeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method SendCode not implemented")
}
func (UnimplementedAccountServiceServer) Login(context.Context, *LoginRequest) (*LoginResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Login not implemented")
}
func (UnimplementedAccountServiceServer) RefreshSession(context.Context, *RefreshSessionRequest) (*LoginResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method RefreshSession not implemented")
}
func (UnimplementedAccountServiceServer) RegisterPassword(context.Context, *PasswordRequest) (*LoginResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method RegisterPassword not implemented")
}
func (UnimplementedAccountServiceServer) LoginPassword(context.Context, *PasswordRequest) (*LoginResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method LoginPassword not implemented")
}
func (UnimplementedAccountServiceServer) mustEmbedUnimplementedAccountServiceServer() {}
func (UnimplementedAccountServiceServer) testEmbeddedByValue()                        {}

// 可以嵌入 UnsafeAccountServiceServer，以放弃该服务的前向兼容。
// 不建议使用此接口。向 AccountServiceServer 新增方法
// 会导致编译错误。
type UnsafeAccountServiceServer interface {
	mustEmbedUnimplementedAccountServiceServer()
}

func RegisterAccountServiceServer(s grpc.ServiceRegistrar, srv AccountServiceServer) {
	// 如果下面的调用发生 panic，说明 UnimplementedAccountServiceServer
	// 是按指针嵌入且为 nil。调用未实现的方法就会 panic，
	// 因此在初始化时做此检查，
	// 避免以后因 I/O 在运行时才暴露。
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&AccountService_ServiceDesc, srv)
}

func _AccountService_SendCode_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendCodeRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AccountServiceServer).SendCode(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AccountService_SendCode_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AccountServiceServer).SendCode(ctx, req.(*SendCodeRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AccountService_Login_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(LoginRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AccountServiceServer).Login(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AccountService_Login_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AccountServiceServer).Login(ctx, req.(*LoginRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AccountService_RefreshSession_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RefreshSessionRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AccountServiceServer).RefreshSession(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AccountService_RefreshSession_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AccountServiceServer).RefreshSession(ctx, req.(*RefreshSessionRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AccountService_RegisterPassword_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PasswordRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AccountServiceServer).RegisterPassword(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AccountService_RegisterPassword_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AccountServiceServer).RegisterPassword(ctx, req.(*PasswordRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AccountService_LoginPassword_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PasswordRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AccountServiceServer).LoginPassword(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AccountService_LoginPassword_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AccountServiceServer).LoginPassword(ctx, req.(*PasswordRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// AccountService_ServiceDesc 是 AccountService 服务的 grpc.ServiceDesc。
// 它只供直接传给 grpc.RegisterService，
// 不要内省或修改（即使是副本也不要）。
var AccountService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "dating.account.v1.AccountService",
	HandlerType: (*AccountServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "SendCode",
			Handler:    _AccountService_SendCode_Handler,
		},
		{
			MethodName: "Login",
			Handler:    _AccountService_Login_Handler,
		},
		{
			MethodName: "RefreshSession",
			Handler:    _AccountService_RefreshSession_Handler,
		},
		{
			MethodName: "RegisterPassword",
			Handler:    _AccountService_RegisterPassword_Handler,
		},
		{
			MethodName: "LoginPassword",
			Handler:    _AccountService_LoginPassword_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "dating/account/v1/account.proto",
}

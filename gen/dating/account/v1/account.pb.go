// 由 protoc-gen-go 生成的代码。请勿编辑。
// 版本：
// 	protoc-gen-go v1.36.12
// 	protoc        v6.33.0
// 源文件：dating/account/v1/account.proto

package accountv1

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	// 校验本生成代码是否足够新。
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// 校验 runtime/protoimpl 是否足够新。
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type SendCodeRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// 手机号和验证码必须从应用日志中脱敏。
	PhoneNumber    string `protobuf:"bytes,1,opt,name=phone_number,json=phoneNumber,proto3" json:"phone_number,omitempty"`
	IdempotencyKey string `protobuf:"bytes,2,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *SendCodeRequest) Reset() {
	*x = SendCodeRequest{}
	mi := &file_dating_account_v1_account_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendCodeRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendCodeRequest) ProtoMessage() {}

func (x *SendCodeRequest) ProtoReflect() protoreflect.Message {
	mi := &file_dating_account_v1_account_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 SendCodeRequest.ProtoReflect.Descriptor。
func (*SendCodeRequest) Descriptor() ([]byte, []int) {
	return file_dating_account_v1_account_proto_rawDescGZIP(), []int{0}
}

func (x *SendCodeRequest) GetPhoneNumber() string {
	if x != nil {
		return x.PhoneNumber
	}
	return ""
}

func (x *SendCodeRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type SendCodeResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ChallengeId   string                 `protobuf:"bytes,1,opt,name=challenge_id,json=challengeId,proto3" json:"challenge_id,omitempty"`
	ExpiresAt     *timestamppb.Timestamp `protobuf:"bytes,2,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SendCodeResponse) Reset() {
	*x = SendCodeResponse{}
	mi := &file_dating_account_v1_account_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendCodeResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendCodeResponse) ProtoMessage() {}

func (x *SendCodeResponse) ProtoReflect() protoreflect.Message {
	mi := &file_dating_account_v1_account_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 SendCodeResponse.ProtoReflect.Descriptor。
func (*SendCodeResponse) Descriptor() ([]byte, []int) {
	return file_dating_account_v1_account_proto_rawDescGZIP(), []int{1}
}

func (x *SendCodeResponse) GetChallengeId() string {
	if x != nil {
		return x.ChallengeId
	}
	return ""
}

func (x *SendCodeResponse) GetExpiresAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ExpiresAt
	}
	return nil
}

type LoginRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// 旧版短信验证。使用微信登录时不要填写。
	//
	// 已弃用：在 dating/account/v1/account.proto 中标记为已弃用。
	ChallengeId string `protobuf:"bytes,1,opt,name=challenge_id,json=challengeId,proto3" json:"challenge_id,omitempty"`
	// 微信开放平台移动端 SDK 返回的一次性授权码。
	Code string `protobuf:"bytes,2,opt,name=code,proto3" json:"code,omitempty"`
	// 可选的客户端安装标识。刷新时使用同一个值。
	DeviceId       string `protobuf:"bytes,3,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	IdempotencyKey string `protobuf:"bytes,4,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *LoginRequest) Reset() {
	*x = LoginRequest{}
	mi := &file_dating_account_v1_account_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *LoginRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LoginRequest) ProtoMessage() {}

func (x *LoginRequest) ProtoReflect() protoreflect.Message {
	mi := &file_dating_account_v1_account_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 LoginRequest.ProtoReflect.Descriptor。
func (*LoginRequest) Descriptor() ([]byte, []int) {
	return file_dating_account_v1_account_proto_rawDescGZIP(), []int{2}
}

// 已弃用：在 dating/account/v1/account.proto 中标记为已弃用。
func (x *LoginRequest) GetChallengeId() string {
	if x != nil {
		return x.ChallengeId
	}
	return ""
}

func (x *LoginRequest) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *LoginRequest) GetDeviceId() string {
	if x != nil {
		return x.DeviceId
	}
	return ""
}

func (x *LoginRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type RefreshSessionRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	RefreshToken   string                 `protobuf:"bytes,1,opt,name=refresh_token,json=refreshToken,proto3" json:"refresh_token,omitempty"`
	DeviceId       string                 `protobuf:"bytes,2,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	IdempotencyKey string                 `protobuf:"bytes,3,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *RefreshSessionRequest) Reset() {
	*x = RefreshSessionRequest{}
	mi := &file_dating_account_v1_account_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RefreshSessionRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RefreshSessionRequest) ProtoMessage() {}

func (x *RefreshSessionRequest) ProtoReflect() protoreflect.Message {
	mi := &file_dating_account_v1_account_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 RefreshSessionRequest.ProtoReflect.Descriptor。
func (*RefreshSessionRequest) Descriptor() ([]byte, []int) {
	return file_dating_account_v1_account_proto_rawDescGZIP(), []int{3}
}

func (x *RefreshSessionRequest) GetRefreshToken() string {
	if x != nil {
		return x.RefreshToken
	}
	return ""
}

func (x *RefreshSessionRequest) GetDeviceId() string {
	if x != nil {
		return x.DeviceId
	}
	return ""
}

func (x *RefreshSessionRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type LoginResponse struct {
	state        protoimpl.MessageState `protogen:"open.v1"`
	UserId       string                 `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	AccessToken  string                 `protobuf:"bytes,2,opt,name=access_token,json=accessToken,proto3" json:"access_token,omitempty"`
	RefreshToken string                 `protobuf:"bytes,3,opt,name=refresh_token,json=refreshToken,proto3" json:"refresh_token,omitempty"`
	// 应用访问令牌的过期时间。
	ExpiresAt *timestamppb.Timestamp `protobuf:"bytes,4,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	// 为 true 表示本次登录创建了账号。ProtoJSON 省略该字段表示 false。
	IsNewUser     bool `protobuf:"varint,5,opt,name=is_new_user,json=isNewUser,proto3" json:"is_new_user,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *LoginResponse) Reset() {
	*x = LoginResponse{}
	mi := &file_dating_account_v1_account_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *LoginResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LoginResponse) ProtoMessage() {}

func (x *LoginResponse) ProtoReflect() protoreflect.Message {
	mi := &file_dating_account_v1_account_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 LoginResponse.ProtoReflect.Descriptor。
func (*LoginResponse) Descriptor() ([]byte, []int) {
	return file_dating_account_v1_account_proto_rawDescGZIP(), []int{4}
}

func (x *LoginResponse) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *LoginResponse) GetAccessToken() string {
	if x != nil {
		return x.AccessToken
	}
	return ""
}

func (x *LoginResponse) GetRefreshToken() string {
	if x != nil {
		return x.RefreshToken
	}
	return ""
}

func (x *LoginResponse) GetExpiresAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ExpiresAt
	}
	return nil
}

func (x *LoginResponse) GetIsNewUser() bool {
	if x != nil {
		return x.IsNewUser
	}
	return false
}

type PasswordRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	// 3 到 32 个 ASCII 字母、数字或下划线，用户名不区分大小写。
	Username string `protobuf:"bytes,1,opt,name=username,proto3" json:"username,omitempty"`
	// 密码的原始 UTF-8 编码长度为 8 到 72 字节。
	Password string `protobuf:"bytes,2,opt,name=password,proto3" json:"password,omitempty"`
	// 可选。刷新令牌时使用同一安装标识。
	DeviceId       string `protobuf:"bytes,3,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	IdempotencyKey string `protobuf:"bytes,4,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *PasswordRequest) Reset() {
	*x = PasswordRequest{}
	mi := &file_dating_account_v1_account_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PasswordRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PasswordRequest) ProtoMessage() {}

func (x *PasswordRequest) ProtoReflect() protoreflect.Message {
	mi := &file_dating_account_v1_account_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use PasswordRequest.ProtoReflect.Descriptor instead.
func (*PasswordRequest) Descriptor() ([]byte, []int) {
	return file_dating_account_v1_account_proto_rawDescGZIP(), []int{5}
}

func (x *PasswordRequest) GetUsername() string {
	if x != nil {
		return x.Username
	}
	return ""
}

func (x *PasswordRequest) GetPassword() string {
	if x != nil {
		return x.Password
	}
	return ""
}

func (x *PasswordRequest) GetDeviceId() string {
	if x != nil {
		return x.DeviceId
	}
	return ""
}

func (x *PasswordRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

var File_dating_account_v1_account_proto protoreflect.FileDescriptor

const file_dating_account_v1_account_proto_rawDesc = "" +
	"\n" +
	"\x1fdating/account/v1/account.proto\x12\x11dating.account.v1\x1a\x1fgoogle/protobuf/timestamp.proto\"]\n" +
	"\x0fSendCodeRequest\x12!\n" +
	"\fphone_number\x18\x01 \x01(\tR\vphoneNumber\x12'\n" +
	"\x0fidempotency_key\x18\x02 \x01(\tR\x0eidempotencyKey\"p\n" +
	"\x10SendCodeResponse\x12!\n" +
	"\fchallenge_id\x18\x01 \x01(\tR\vchallengeId\x129\n" +
	"\n" +
	"expires_at\x18\x02 \x01(\v2\x1a.google.protobuf.TimestampR\texpiresAt\"\x8f\x01\n" +
	"\fLoginRequest\x12%\n" +
	"\fchallenge_id\x18\x01 \x01(\tB\x02\x18\x01R\vchallengeId\x12\x12\n" +
	"\x04code\x18\x02 \x01(\tR\x04code\x12\x1b\n" +
	"\tdevice_id\x18\x03 \x01(\tR\bdeviceId\x12'\n" +
	"\x0fidempotency_key\x18\x04 \x01(\tR\x0eidempotencyKey\"\x82\x01\n" +
	"\x15RefreshSessionRequest\x12#\n" +
	"\rrefresh_token\x18\x01 \x01(\tR\frefreshToken\x12\x1b\n" +
	"\tdevice_id\x18\x02 \x01(\tR\bdeviceId\x12'\n" +
	"\x0fidempotency_key\x18\x03 \x01(\tR\x0eidempotencyKey\"\xcb\x01\n" +
	"\rLoginResponse\x12\x17\n" +
	"\auser_id\x18\x01 \x01(\tR\x06userId\x12!\n" +
	"\faccess_token\x18\x02 \x01(\tR\vaccessToken\x12#\n" +
	"\rrefresh_token\x18\x03 \x01(\tR\frefreshToken\x129\n" +
	"\n" +
	"expires_at\x18\x04 \x01(\v2\x1a.google.protobuf.TimestampR\texpiresAt\x12\x1e\n" +
	"\vis_new_user\x18\x05 \x01(\bR\tisNewUser\"\x8f\x01\n" +
	"\x0fPasswordRequest\x12\x1a\n" +
	"\busername\x18\x01 \x01(\tR\busername\x12\x1a\n" +
	"\bpassword\x18\x02 \x01(\tR\bpassword\x12\x1b\n" +
	"\tdevice_id\x18\x03 \x01(\tR\bdeviceId\x12'\n" +
	"\x0fidempotency_key\x18\x04 \x01(\tR\x0eidempotencyKey2\xc5\x03\n" +
	"\x0eAccountService\x12X\n" +
	"\bSendCode\x12\".dating.account.v1.SendCodeRequest\x1a#.dating.account.v1.SendCodeResponse\"\x03\x88\x02\x01\x12J\n" +
	"\x05Login\x12\x1f.dating.account.v1.LoginRequest\x1a .dating.account.v1.LoginResponse\x12\\\n" +
	"\x0eRefreshSession\x12(.dating.account.v1.RefreshSessionRequest\x1a .dating.account.v1.LoginResponse\x12X\n" +
	"\x10RegisterPassword\x12\".dating.account.v1.PasswordRequest\x1a .dating.account.v1.LoginResponse\x12U\n" +
	"\rLoginPassword\x12\".dating.account.v1.PasswordRequest\x1a .dating.account.v1.LoginResponseBEZCgithub.com/99xiangqin/dating-shared/gen/dating/account/v1;accountv1b\x06proto3"

var (
	file_dating_account_v1_account_proto_rawDescOnce sync.Once
	file_dating_account_v1_account_proto_rawDescData []byte
)

func file_dating_account_v1_account_proto_rawDescGZIP() []byte {
	file_dating_account_v1_account_proto_rawDescOnce.Do(func() {
		file_dating_account_v1_account_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_dating_account_v1_account_proto_rawDesc), len(file_dating_account_v1_account_proto_rawDesc)))
	})
	return file_dating_account_v1_account_proto_rawDescData
}

var file_dating_account_v1_account_proto_msgTypes = make([]protoimpl.MessageInfo, 6)
var file_dating_account_v1_account_proto_goTypes = []any{
	(*SendCodeRequest)(nil),       // 0: dating.account.v1.SendCodeRequest
	(*SendCodeResponse)(nil),      // 1: dating.account.v1.SendCodeResponse
	(*LoginRequest)(nil),          // 2: dating.account.v1.LoginRequest
	(*RefreshSessionRequest)(nil), // 3: dating.account.v1.RefreshSessionRequest
	(*LoginResponse)(nil),         // 4: dating.account.v1.LoginResponse
	(*PasswordRequest)(nil),       // 5: dating.account.v1.PasswordRequest
	(*timestamppb.Timestamp)(nil), // 6: google.protobuf.Timestamp
}
var file_dating_account_v1_account_proto_depIdxs = []int32{
	6, // 0: dating.account.v1.SendCodeResponse.expires_at:type_name -> google.protobuf.Timestamp
	6, // 1: dating.account.v1.LoginResponse.expires_at:type_name -> google.protobuf.Timestamp
	0, // 2: dating.account.v1.AccountService.SendCode:input_type -> dating.account.v1.SendCodeRequest
	2, // 3: dating.account.v1.AccountService.Login:input_type -> dating.account.v1.LoginRequest
	3, // 4: dating.account.v1.AccountService.RefreshSession:input_type -> dating.account.v1.RefreshSessionRequest
	5, // 5: dating.account.v1.AccountService.RegisterPassword:input_type -> dating.account.v1.PasswordRequest
	5, // 6: dating.account.v1.AccountService.LoginPassword:input_type -> dating.account.v1.PasswordRequest
	1, // 7: dating.account.v1.AccountService.SendCode:output_type -> dating.account.v1.SendCodeResponse
	4, // 8: dating.account.v1.AccountService.Login:output_type -> dating.account.v1.LoginResponse
	4, // 9: dating.account.v1.AccountService.RefreshSession:output_type -> dating.account.v1.LoginResponse
	4, // 10: dating.account.v1.AccountService.RegisterPassword:output_type -> dating.account.v1.LoginResponse
	4, // 11: dating.account.v1.AccountService.LoginPassword:output_type -> dating.account.v1.LoginResponse
	7, // [7:12] 是方法 output_type 的子列表
	2, // [2:7] 是方法 input_type 的子列表
	2, // [2:2] 是扩展 type_name 的子列表
	2, // [2:2] 是扩展 extendee 的子列表
	0, // [0:2] 是字段 type_name 的子列表
}

func init() { file_dating_account_v1_account_proto_init() }
func file_dating_account_v1_account_proto_init() {
	if File_dating_account_v1_account_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_dating_account_v1_account_proto_rawDesc), len(file_dating_account_v1_account_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   6,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_dating_account_v1_account_proto_goTypes,
		DependencyIndexes: file_dating_account_v1_account_proto_depIdxs,
		MessageInfos:      file_dating_account_v1_account_proto_msgTypes,
	}.Build()
	File_dating_account_v1_account_proto = out.File
	file_dating_account_v1_account_proto_goTypes = nil
	file_dating_account_v1_account_proto_depIdxs = nil
}

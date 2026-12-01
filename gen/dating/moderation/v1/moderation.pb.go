// 由 protoc-gen-go 生成的代码。请勿编辑。
// 版本：
// 	protoc-gen-go v1.36.12
// 	protoc        v6.33.0
// 源文件：dating/moderation/v1/moderation.proto

package moderationv1

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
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

type ReviewDecision int32

const (
	ReviewDecision_REVIEW_DECISION_UNSPECIFIED ReviewDecision = 0
	ReviewDecision_REVIEW_DECISION_ALLOW       ReviewDecision = 1
	ReviewDecision_REVIEW_DECISION_REJECT      ReviewDecision = 2
	ReviewDecision_REVIEW_DECISION_ESCALATE    ReviewDecision = 3
)

// ReviewDecision 的枚举值映射。
var (
	ReviewDecision_name = map[int32]string{
		0: "REVIEW_DECISION_UNSPECIFIED",
		1: "REVIEW_DECISION_ALLOW",
		2: "REVIEW_DECISION_REJECT",
		3: "REVIEW_DECISION_ESCALATE",
	}
	ReviewDecision_value = map[string]int32{
		"REVIEW_DECISION_UNSPECIFIED": 0,
		"REVIEW_DECISION_ALLOW":       1,
		"REVIEW_DECISION_REJECT":      2,
		"REVIEW_DECISION_ESCALATE":    3,
	}
)

func (x ReviewDecision) Enum() *ReviewDecision {
	p := new(ReviewDecision)
	*p = x
	return p
}

func (x ReviewDecision) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (ReviewDecision) Descriptor() protoreflect.EnumDescriptor {
	return file_dating_moderation_v1_moderation_proto_enumTypes[0].Descriptor()
}

func (ReviewDecision) Type() protoreflect.EnumType {
	return &file_dating_moderation_v1_moderation_proto_enumTypes[0]
}

func (x ReviewDecision) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// 已弃用：请改用 ReviewDecision.Descriptor。
func (ReviewDecision) EnumDescriptor() ([]byte, []int) {
	return file_dating_moderation_v1_moderation_proto_rawDescGZIP(), []int{0}
}

type SubmitReportRequest struct {
	state        protoimpl.MessageState `protogen:"open.v1"`
	TargetUserId string                 `protobuf:"bytes,1,opt,name=target_user_id,json=targetUserId,proto3" json:"target_user_id,omitempty"`
	Reason       string                 `protobuf:"bytes,2,opt,name=reason,proto3" json:"reason,omitempty"`
	// 受访问控制的对象或消息引用，不是原始身份材料。
	EvidenceReferences []string `protobuf:"bytes,3,rep,name=evidence_references,json=evidenceReferences,proto3" json:"evidence_references,omitempty"`
	IdempotencyKey     string   `protobuf:"bytes,4,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields      protoimpl.UnknownFields
	sizeCache          protoimpl.SizeCache
}

func (x *SubmitReportRequest) Reset() {
	*x = SubmitReportRequest{}
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitReportRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitReportRequest) ProtoMessage() {}

func (x *SubmitReportRequest) ProtoReflect() protoreflect.Message {
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 SubmitReportRequest.ProtoReflect.Descriptor。
func (*SubmitReportRequest) Descriptor() ([]byte, []int) {
	return file_dating_moderation_v1_moderation_proto_rawDescGZIP(), []int{0}
}

func (x *SubmitReportRequest) GetTargetUserId() string {
	if x != nil {
		return x.TargetUserId
	}
	return ""
}

func (x *SubmitReportRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

func (x *SubmitReportRequest) GetEvidenceReferences() []string {
	if x != nil {
		return x.EvidenceReferences
	}
	return nil
}

func (x *SubmitReportRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type SubmitReportResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	CaseId        string                 `protobuf:"bytes,1,opt,name=case_id,json=caseId,proto3" json:"case_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubmitReportResponse) Reset() {
	*x = SubmitReportResponse{}
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitReportResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitReportResponse) ProtoMessage() {}

func (x *SubmitReportResponse) ProtoReflect() protoreflect.Message {
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 SubmitReportResponse.ProtoReflect.Descriptor。
func (*SubmitReportResponse) Descriptor() ([]byte, []int) {
	return file_dating_moderation_v1_moderation_proto_rawDescGZIP(), []int{1}
}

func (x *SubmitReportResponse) GetCaseId() string {
	if x != nil {
		return x.CaseId
	}
	return ""
}

type ReviewRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	CaseId          string                 `protobuf:"bytes,1,opt,name=case_id,json=caseId,proto3" json:"case_id,omitempty"`
	Decision        ReviewDecision         `protobuf:"varint,2,opt,name=decision,proto3,enum=dating.moderation.v1.ReviewDecision" json:"decision,omitempty"`
	Note            string                 `protobuf:"bytes,3,opt,name=note,proto3" json:"note,omitempty"`
	ExpectedVersion uint64                 `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	IdempotencyKey  string                 `protobuf:"bytes,5,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *ReviewRequest) Reset() {
	*x = ReviewRequest{}
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReviewRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReviewRequest) ProtoMessage() {}

func (x *ReviewRequest) ProtoReflect() protoreflect.Message {
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 ReviewRequest.ProtoReflect.Descriptor。
func (*ReviewRequest) Descriptor() ([]byte, []int) {
	return file_dating_moderation_v1_moderation_proto_rawDescGZIP(), []int{2}
}

func (x *ReviewRequest) GetCaseId() string {
	if x != nil {
		return x.CaseId
	}
	return ""
}

func (x *ReviewRequest) GetDecision() ReviewDecision {
	if x != nil {
		return x.Decision
	}
	return ReviewDecision_REVIEW_DECISION_UNSPECIFIED
}

func (x *ReviewRequest) GetNote() string {
	if x != nil {
		return x.Note
	}
	return ""
}

func (x *ReviewRequest) GetExpectedVersion() uint64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *ReviewRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type ReviewResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	CaseId        string                 `protobuf:"bytes,1,opt,name=case_id,json=caseId,proto3" json:"case_id,omitempty"`
	Version       uint64                 `protobuf:"varint,2,opt,name=version,proto3" json:"version,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ReviewResponse) Reset() {
	*x = ReviewResponse{}
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReviewResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReviewResponse) ProtoMessage() {}

func (x *ReviewResponse) ProtoReflect() protoreflect.Message {
	mi := &file_dating_moderation_v1_moderation_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// 已弃用：请改用 ReviewResponse.ProtoReflect.Descriptor。
func (*ReviewResponse) Descriptor() ([]byte, []int) {
	return file_dating_moderation_v1_moderation_proto_rawDescGZIP(), []int{3}
}

func (x *ReviewResponse) GetCaseId() string {
	if x != nil {
		return x.CaseId
	}
	return ""
}

func (x *ReviewResponse) GetVersion() uint64 {
	if x != nil {
		return x.Version
	}
	return 0
}

var File_dating_moderation_v1_moderation_proto protoreflect.FileDescriptor

const file_dating_moderation_v1_moderation_proto_rawDesc = "" +
	"\n" +
	"%dating/moderation/v1/moderation.proto\x12\x14dating.moderation.v1\"\xad\x01\n" +
	"\x13SubmitReportRequest\x12$\n" +
	"\x0etarget_user_id\x18\x01 \x01(\tR\ftargetUserId\x12\x16\n" +
	"\x06reason\x18\x02 \x01(\tR\x06reason\x12/\n" +
	"\x13evidence_references\x18\x03 \x03(\tR\x12evidenceReferences\x12'\n" +
	"\x0fidempotency_key\x18\x04 \x01(\tR\x0eidempotencyKey\"/\n" +
	"\x14SubmitReportResponse\x12\x17\n" +
	"\acase_id\x18\x01 \x01(\tR\x06caseId\"\xd2\x01\n" +
	"\rReviewRequest\x12\x17\n" +
	"\acase_id\x18\x01 \x01(\tR\x06caseId\x12@\n" +
	"\bdecision\x18\x02 \x01(\x0e2$.dating.moderation.v1.ReviewDecisionR\bdecision\x12\x12\n" +
	"\x04note\x18\x03 \x01(\tR\x04note\x12)\n" +
	"\x10expected_version\x18\x04 \x01(\x04R\x0fexpectedVersion\x12'\n" +
	"\x0fidempotency_key\x18\x05 \x01(\tR\x0eidempotencyKey\"C\n" +
	"\x0eReviewResponse\x12\x17\n" +
	"\acase_id\x18\x01 \x01(\tR\x06caseId\x12\x18\n" +
	"\aversion\x18\x02 \x01(\x04R\aversion*\x86\x01\n" +
	"\x0eReviewDecision\x12\x1f\n" +
	"\x1bREVIEW_DECISION_UNSPECIFIED\x10\x00\x12\x19\n" +
	"\x15REVIEW_DECISION_ALLOW\x10\x01\x12\x1a\n" +
	"\x16REVIEW_DECISION_REJECT\x10\x02\x12\x1c\n" +
	"\x18REVIEW_DECISION_ESCALATE\x10\x032\xcf\x01\n" +
	"\x11ModerationService\x12e\n" +
	"\fSubmitReport\x12).dating.moderation.v1.SubmitReportRequest\x1a*.dating.moderation.v1.SubmitReportResponse\x12S\n" +
	"\x06Review\x12#.dating.moderation.v1.ReviewRequest\x1a$.dating.moderation.v1.ReviewResponseBKZIgithub.com/99xiangqin/dating-shared/gen/dating/moderation/v1;moderationv1b\x06proto3"

var (
	file_dating_moderation_v1_moderation_proto_rawDescOnce sync.Once
	file_dating_moderation_v1_moderation_proto_rawDescData []byte
)

func file_dating_moderation_v1_moderation_proto_rawDescGZIP() []byte {
	file_dating_moderation_v1_moderation_proto_rawDescOnce.Do(func() {
		file_dating_moderation_v1_moderation_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_dating_moderation_v1_moderation_proto_rawDesc), len(file_dating_moderation_v1_moderation_proto_rawDesc)))
	})
	return file_dating_moderation_v1_moderation_proto_rawDescData
}

var file_dating_moderation_v1_moderation_proto_enumTypes = make([]protoimpl.EnumInfo, 1)
var file_dating_moderation_v1_moderation_proto_msgTypes = make([]protoimpl.MessageInfo, 4)
var file_dating_moderation_v1_moderation_proto_goTypes = []any{
	(ReviewDecision)(0),          // 0: dating.moderation.v1.ReviewDecision
	(*SubmitReportRequest)(nil),  // 1: dating.moderation.v1.SubmitReportRequest
	(*SubmitReportResponse)(nil), // 2: dating.moderation.v1.SubmitReportResponse
	(*ReviewRequest)(nil),        // 3: dating.moderation.v1.ReviewRequest
	(*ReviewResponse)(nil),       // 4: dating.moderation.v1.ReviewResponse
}
var file_dating_moderation_v1_moderation_proto_depIdxs = []int32{
	0, // 0: dating.moderation.v1.ReviewRequest.decision:type_name -> dating.moderation.v1.ReviewDecision
	1, // 1: dating.moderation.v1.ModerationService.SubmitReport:input_type -> dating.moderation.v1.SubmitReportRequest
	3, // 2: dating.moderation.v1.ModerationService.Review:input_type -> dating.moderation.v1.ReviewRequest
	2, // 3: dating.moderation.v1.ModerationService.SubmitReport:output_type -> dating.moderation.v1.SubmitReportResponse
	4, // 4: dating.moderation.v1.ModerationService.Review:output_type -> dating.moderation.v1.ReviewResponse
	3, // [3:5] 是方法 output_type 的子列表
	1, // [1:3] 是方法 input_type 的子列表
	1, // [1:1] 是扩展 type_name 的子列表
	1, // [1:1] 是扩展 extendee 的子列表
	0, // [0:1] 是字段 type_name 的子列表
}

func init() { file_dating_moderation_v1_moderation_proto_init() }
func file_dating_moderation_v1_moderation_proto_init() {
	if File_dating_moderation_v1_moderation_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_dating_moderation_v1_moderation_proto_rawDesc), len(file_dating_moderation_v1_moderation_proto_rawDesc)),
			NumEnums:      1,
			NumMessages:   4,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_dating_moderation_v1_moderation_proto_goTypes,
		DependencyIndexes: file_dating_moderation_v1_moderation_proto_depIdxs,
		EnumInfos:         file_dating_moderation_v1_moderation_proto_enumTypes,
		MessageInfos:      file_dating_moderation_v1_moderation_proto_msgTypes,
	}.Build()
	File_dating_moderation_v1_moderation_proto = out.File
	file_dating_moderation_v1_moderation_proto_goTypes = nil
	file_dating_moderation_v1_moderation_proto_depIdxs = nil
}

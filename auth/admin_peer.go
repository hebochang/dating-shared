package auth

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

const moderationReviewMethod = "/dating.moderation.v1.ModerationService/Review"

// AdminPeerInterceptor 要求审核 Review 时出示 admin-api 工作负载已验证的客户端
// 证书。仅安装在 mTLS RPC 监听器上，
// 并且要装在共享服务凭证拦截器之后。
func AdminPeerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, request any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if info.FullMethod != moderationReviewMethod {
			return handler(ctx, request)
		}
		remote, ok := peer.FromContext(ctx)
		if !ok {
			return nil, status.Error(codes.PermissionDenied, "admin workload identity required")
		}
		identity, ok := remote.AuthInfo.(credentials.TLSInfo)
		if !ok || !identity.State.HandshakeComplete || len(identity.State.VerifiedChains) == 0 || len(identity.State.VerifiedChains[0]) == 0 || len(identity.State.PeerCertificates) == 0 {
			return nil, status.Error(codes.PermissionDenied, "admin workload identity required")
		}
		leaf := identity.State.VerifiedChains[0][0]
		if leaf == nil || identity.State.PeerCertificates[0] == nil || !leaf.Equal(identity.State.PeerCertificates[0]) {
			return nil, status.Error(codes.PermissionDenied, "admin workload identity required")
		}
		for _, name := range leaf.DNSNames {
			if name == "admin-api" {
				return handler(ctx, request)
			}
		}
		return nil, status.Error(codes.PermissionDenied, "admin workload identity required")
	}
}

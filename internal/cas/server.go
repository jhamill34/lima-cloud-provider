package cas

import (
	"context"
	"lima-cloud-provider/internal/lima"
	pb "lima-cloud-provider/pkg/k8s"
)

type CasServer struct {
	pb.UnimplementedCloudProviderServer

	limaCtl *lima.LimaControl
}

func NewCasServer(limaCtl *lima.LimaControl) *CasServer {
	return &CasServer{
		limaCtl: limaCtl,
	}
}

// Required

func (s *CasServer) NodeGroups(
	ctx context.Context,
	req *pb.NodeGroupsRequest,
) (*pb.NodeGroupsResponse, error) {
	pools := s.limaCtl.Pools(ctx)
	nodeGroups := make([]*pb.NodeGroup, len(pools))

	for i, p := range pools {
		nodeGroups[i] = &pb.NodeGroup{
			Id:      p.Name,
			MinSize: int32(p.Min),
			MaxSize: int32(p.Max),
		}
	}

	return &pb.NodeGroupsResponse{
		NodeGroups: nodeGroups,
	}, nil
}

func (s *CasServer) NodeGroupNodes(
	ctx context.Context,
	req *pb.NodeGroupNodesRequest,
) (*pb.NodeGroupNodesResponse, error) {
	return nil, nil
}

func (s *CasServer) NodeGroupIncreaseSize(
	ctx context.Context,
	req *pb.NodeGroupIncreaseSizeRequest,
) (*pb.NodeGroupIncreaseSizeResponse, error) {
	return nil, nil
}

// Should Have

func (s *CasServer) NodeGroupTargetSize(
	ctx context.Context,
	req *pb.NodeGroupTargetSizeRequest,
) (*pb.NodeGroupTargetSizeResponse, error) {
	return nil, nil
}

func (s *CasServer) NodeGroupDeleteNodes(
	ctx context.Context,
	req *pb.NodeGroupDeleteNodesRequest,
) (*pb.NodeGroupDeleteNodesResponse, error) {
	return nil, nil
}

func (s *CasServer) NodeGroupDecreaseTargetSize(
	ctx context.Context,
	req *pb.NodeGroupDecreaseTargetSizeRequest,
) (*pb.NodeGroupDecreaseTargetSizeResponse, error) {
	return nil, nil
}

// Nice to have

func (s *CasServer) Refresh(
	ctx context.Context,
	req *pb.RefreshRequest,
) (*pb.RefreshResponse, error) {
	return nil, nil
}

func (s *CasServer) NodeGroupTemplateNodeInfo(
	ctx context.Context,
	req *pb.NodeGroupTemplateNodeInfoRequest,
) (*pb.NodeGroupTemplateNodeInfoResponse, error) {
	return nil, nil
}

func (s *CasServer) NodeGroupGetOptions(
	ctx context.Context,
	req *pb.NodeGroupAutoscalingOptionsRequest,
) (*pb.NodeGroupAutoscalingOptionsResponse, error) {
	return nil, nil
}

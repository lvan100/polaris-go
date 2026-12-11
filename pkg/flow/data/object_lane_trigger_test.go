// Tencent is pleased to support the open source community by making polaris-go available.
//
// Copyright (C) 2021 Tencent. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// https://opensource.org/licenses/BSD-2.0
//
// Unless required by applicable law or agreed to in writing, software distributed
// under the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR
// CONDITIONS OF ANY KIND, either express or implied. See the License for the
// specific language governing permissions and limitations under the License.

package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/polarismesh/polaris-go/pkg/config"
	"github.com/polarismesh/polaris-go/pkg/model"
)

// assertNoLaneOrNearbyTrigger checks that a request does not wait for the lane
// rules or the nearby-route rule. No released Polaris server answers a
// discovery request of either kind, and a lookup waits for everything it asks
// for, so asking would make every lookup time out. The instances and the
// routing rules are still asked for.
func assertNoLaneOrNearbyTrigger(t *testing.T, common *CommonInstancesRequest) {
	assert.False(t, common.Trigger.EnableDstLane)
	assert.False(t, common.Trigger.EnableSrcLane)
	assert.False(t, common.Trigger.EnableNearbyRoute)
}

// TestInitByGetOneRequest_NoLaneTrigger covers GetOneInstance, with and
// without a source service: the source's routing rule is still asked for.
func TestInitByGetOneRequest_NoLaneTrigger(t *testing.T) {
	cfg := config.NewDefaultConfiguration(nil)

	withSource := &model.GetOneInstanceRequest{}
	withSource.Namespace = "default"
	withSource.Service = "LaneEchoClient"
	withSource.SourceService = &model.ServiceInfo{
		Namespace: "default",
		Service:   "LaneRouterGateway",
	}

	common := &CommonInstancesRequest{}
	common.InitByGetOneRequest(withSource, cfg)

	assert.True(t, common.Trigger.EnableSrcRoute)
	assert.True(t, common.Trigger.EnableDstRoute)
	assertNoLaneOrNearbyTrigger(t, common)

	withoutSource := &model.GetOneInstanceRequest{}
	withoutSource.Namespace = "default"
	withoutSource.Service = "LaneEchoClient"

	common = &CommonInstancesRequest{}
	common.InitByGetOneRequest(withoutSource, cfg)

	assert.False(t, common.Trigger.EnableSrcRoute)
	assertNoLaneOrNearbyTrigger(t, common)
}

// TestInitByGetMultiRequest_NoLaneTrigger covers GetInstances.
func TestInitByGetMultiRequest_NoLaneTrigger(t *testing.T) {
	cfg := config.NewDefaultConfiguration(nil)

	req := &model.GetInstancesRequest{}
	req.Namespace = "default"
	req.Service = "LaneEchoClient"
	req.SourceService = &model.ServiceInfo{
		Namespace: "default",
		Service:   "LaneRouterGateway",
	}

	common := &CommonInstancesRequest{}
	common.InitByGetMultiRequest(req, cfg)

	assert.True(t, common.Trigger.EnableSrcRoute)
	assertNoLaneOrNearbyTrigger(t, common)
}

// TestRefreshByRedirect_NoLaneTrigger covers the lookup that follows a routing
// redirect.
func TestRefreshByRedirect_NoLaneTrigger(t *testing.T) {
	common := &CommonInstancesRequest{}
	common.RefreshByRedirect(&model.ServiceInfo{Namespace: "default", Service: "LaneEchoClient"})

	assert.True(t, common.Trigger.EnableDstRoute)
	assertNoLaneOrNearbyTrigger(t, common)
}

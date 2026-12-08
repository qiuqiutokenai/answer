/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package usercommon

import (
	"context"
	"time"

	"github.com/apache/answer/internal/entity"
	"github.com/apache/answer/internal/schema"
	"github.com/apache/answer/internal/service/role"
	"github.com/segmentfault/pacman/log"
)

// ConnectorBasicProvider is the slug stored for connector-basic (通用连接器).
const ConnectorBasicProvider = "basic"

// ConnectorBasicExternalIDs returns each user's newest connector-basic external id.
func ConnectorBasicExternalIDs(logins []*entity.UserExternalLogin) map[string]string {
	externalIDs := make(map[string]string)
	updatedAt := make(map[string]time.Time)
	for _, login := range logins {
		if login == nil || login.Provider != ConnectorBasicProvider || len(login.ExternalID) == 0 {
			continue
		}
		if prev, ok := updatedAt[login.UserID]; ok && !login.UpdatedAt.After(prev) {
			continue
		}
		externalIDs[login.UserID] = login.ExternalID
		updatedAt[login.UserID] = login.UpdatedAt
	}
	return externalIDs
}

// AdminConnectorExternalIDs returns connector-basic ids when the viewer is an administrator.
// Other viewers receive an empty map so the id is not included in public responses.
func (us *UserCommon) AdminConnectorExternalIDs(ctx context.Context, viewerID string, userIDs []string) map[string]string {
	if len(viewerID) == 0 || len(userIDs) == 0 || us.userExternalLoginRepo == nil {
		return map[string]string{}
	}
	roleID, err := us.userRoleService.GetUserRole(ctx, viewerID)
	if err != nil || roleID != role.RoleAdminID {
		return map[string]string{}
	}
	logins, err := us.userExternalLoginRepo.GetByUserIDs(ctx, userIDs)
	if err != nil {
		log.Error(err)
		return map[string]string{}
	}
	return ConnectorBasicExternalIDs(logins)
}

// AttachAdminConnectorExternalID sets ExternalID on the given users when the viewer is an administrator.
func (us *UserCommon) AttachAdminConnectorExternalID(ctx context.Context, viewerID string, users ...*schema.UserBasicInfo) {
	ids := make([]string, 0, len(users))
	for _, user := range users {
		if user != nil && len(user.ID) > 0 {
			ids = append(ids, user.ID)
		}
	}
	externalIDs := us.AdminConnectorExternalIDs(ctx, viewerID, ids)
	for _, user := range users {
		if user == nil {
			continue
		}
		if externalID := externalIDs[user.ID]; len(externalID) > 0 {
			user.ExternalID = externalID
		}
	}
}

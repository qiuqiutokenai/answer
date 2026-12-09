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

package file_record

import (
	"net/url"
	"path"
	"strings"

	"github.com/apache/answer/internal/base/constant"
	"github.com/apache/answer/plugin"
)

// AvatarObjectPath returns the object path stored for a remote avatar URL.
// The path is the avatar/ segment of the URL, which is also a substring of the
// public URL so later cleanup can tell the object is still in use.
func AvatarObjectPath(rawURL string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return "", false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", false
	}

	cleanPath := path.Clean(parsed.Path)
	if !strings.HasPrefix(cleanPath, "/") {
		cleanPath = "/" + cleanPath
	}
	marker := "/" + constant.AvatarSubPath + "/"
	idx := strings.Index(cleanPath, marker)
	if idx < 0 {
		return "", false
	}
	rel := cleanPath[idx+1:]
	if rel == constant.AvatarSubPath+"/" || strings.Contains(rel, "..") {
		return "", false
	}
	ext := strings.ToLower(path.Ext(rel))
	if _, ok := plugin.DefaultFileTypeCheckMapping[plugin.UserAvatar][ext]; !ok {
		return "", false
	}
	if len(rel) > 256 {
		return "", false
	}
	return rel, true
}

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

import "testing"

func TestAvatarObjectPath(t *testing.T) {
	const ossURL = "https://answer.oss.qiuqiutoken.net/answer/data/avatar/17967839839522067399a865993.jpg"
	got, ok := AvatarObjectPath(ossURL)
	if !ok {
		t.Fatalf("expected oss avatar url to be accepted")
	}
	if got != "avatar/17967839839522067399a865993.jpg" {
		t.Fatalf("object path = %q", got)
	}

	rejected := []string{
		"",
		"not a url",
		"javascript:alert(1)",
		"https://example.com/uploads/post/a.jpg",
		"https://example.com/avatar/a.gif",
		"https://example.com/avatar/../../etc/passwd.jpg",
	}
	for _, rawURL := range rejected {
		if _, ok := AvatarObjectPath(rawURL); ok {
			t.Fatalf("expected %q to be rejected", rawURL)
		}
	}

	webp, ok := AvatarObjectPath("http://cdn.example.com/bucket/avatar/photo.webp")
	if !ok || webp != "avatar/photo.webp" {
		t.Fatalf("webp path = %q ok=%v", webp, ok)
	}
}

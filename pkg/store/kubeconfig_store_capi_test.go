// Copyright 2024 The Kubeswitch authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package store

import (
	"testing"

	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestLatestClusterGVK(t *testing.T) {
	tests := []struct {
		name     string
		versions []string
		expected string
	}{
		{name: "only v1beta1 is served", versions: []string{"v1beta1"}, expected: "v1beta1"},
		{name: "v1beta1 is listed first", versions: []string{"v1beta1", "v1beta2"}, expected: "v1beta2"},
		{name: "v1beta2 is listed first", versions: []string{"v1beta2", "v1beta1"}, expected: "v1beta2"},
		{name: "stable version is preferred", versions: []string{"v1beta2", "v1"}, expected: "v1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)

			mapper := meta.MultiRESTMapper{}
			for _, v := range tt.versions {
				gv := schema.GroupVersion{Group: capiClusterGroupKind.Group, Version: v}
				versionMapper := meta.NewDefaultRESTMapper([]schema.GroupVersion{gv})
				versionMapper.Add(gv.WithKind(capiClusterGroupKind.Kind), meta.RESTScopeNamespace)
				mapper = append(mapper, versionMapper)
			}

			gvk, err := latestClusterGVK(mapper)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(gvk).To(Equal(capiClusterGroupKind.WithVersion(tt.expected)))
		})
	}
}

func TestLatestClusterGVKWithoutCAPI(t *testing.T) {
	g := NewWithT(t)

	_, err := latestClusterGVK(meta.MultiRESTMapper{})
	g.Expect(meta.IsNoMatchError(err)).To(BeTrue())
}

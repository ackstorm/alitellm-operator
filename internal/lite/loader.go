// SPDX-License-Identifier: MIT

// Package lite runs the operator without Kubernetes: a private kube-apiserver
// and etcd, CRs loaded from a folder, and the unchanged manager (internal/app).
package lite

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	k8syaml "k8s.io/apimachinery/pkg/util/yaml"
	sigsyaml "sigs.k8s.io/yaml"

	litellmv1alpha1 "github.com/ackstorm/alitellm-operator/api/litellm/v1alpha1"
)

// ManagedLabel marks every object the loader applied. Prune deletes the
// labelled objects whose file is gone; Discovery children never carry it.
const ManagedLabel = "lite.alitellm.ackstorm.ai/managed"

const (
	fieldOwner = "alitellm-lite"
	keyKind    = "LiteLLMKey"
)

// ${NAME} only: a bare $ stays, because Discovery filters are RE2.
var placeholder = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Object is one document loaded from the config folder.
type Object struct {
	File string // relative to the config folder, for error messages
	Obj  *unstructured.Unstructured
}

// AllowedKinds is v1 Secret plus every litellm.ackstorm.ai kind the scheme
// registers (a kind X with an XList), minus LiteLLMKey. A new CRD needs no
// change here.
func AllowedKinds(scheme *runtime.Scheme) map[schema.GroupVersionKind]bool {
	kinds := map[schema.GroupVersionKind]bool{corev1.SchemeGroupVersion.WithKind("Secret"): true}
	known := scheme.KnownTypes(litellmv1alpha1.GroupVersion)
	for kind := range known {
		if strings.HasSuffix(kind, "List") || kind == keyKind {
			continue
		}
		if _, ok := known[kind+"List"]; ok {
			kinds[litellmv1alpha1.GroupVersion.WithKind(kind)] = true
		}
	}
	return kinds
}

// Load reads every *.yaml / *.yml under dir (lexical order), substitutes
// ${VAR} in string values from getenv, and stamps namespace + ManagedLabel.
// Any error names the file.
func Load(dir, namespace string, scheme *runtime.Scheme, getenv func(string) (string, bool)) ([]Object, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ext := filepath.Ext(p); !d.IsDir() && (ext == ".yaml" || ext == ".yml") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read config dir %s: %w", dir, err)
	}

	allowed := AllowedKinds(scheme)
	seen := map[string]string{} // kind/name -> file
	var out []Object
	for _, p := range files {
		rel, _ := filepath.Rel(dir, p)
		objs, err := loadFile(p, getenv)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		for _, o := range objs {
			gvk := o.GroupVersionKind()
			if gvk.Kind == keyKind {
				return nil, fmt.Errorf("%s: %s %q: LiteLLMKey is not supported in lite", rel, gvk.Kind, o.GetName())
			}
			if !allowed[gvk] {
				return nil, fmt.Errorf("%s: kind %s is not supported (allowed: v1 Secret and litellm.ackstorm.ai/v1alpha1 kinds)", rel, gvk)
			}
			id := gvk.Kind + "/" + o.GetName()
			if prev, dup := seen[id]; dup {
				return nil, fmt.Errorf("%s: %s is also defined in %s", rel, id, prev)
			}
			seen[id] = rel
			o.SetNamespace(namespace)
			labels := o.GetLabels()
			if labels == nil {
				labels = map[string]string{}
			}
			labels[ManagedLabel] = "true"
			o.SetLabels(labels)
			out = append(out, Object{File: rel, Obj: o})
		}
	}
	return out, nil
}

func loadFile(path string, getenv func(string) (string, bool)) ([]*unstructured.Unstructured, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- the config folder is the input
	if err != nil {
		return nil, err
	}
	r := k8syaml.NewYAMLReader(bufio.NewReader(bytes.NewReader(raw)))
	var out []*unstructured.Unstructured
	for {
		doc, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		js, err := sigsyaml.YAMLToJSON(doc)
		if err != nil {
			return nil, err
		}
		if s := strings.TrimSpace(string(js)); s == "null" || s == "{}" {
			continue // empty or comment-only document
		}
		obj := &unstructured.Unstructured{}
		if err := obj.UnmarshalJSON(js); err != nil { // keeps integers as int64
			return nil, err
		}
		if _, err := substitute(obj.Object, getenv); err != nil {
			return nil, err
		}
		out = append(out, obj)
	}
}

// substitute replaces ${VAR} in every string leaf, in place. It works on the
// decoded object, not raw bytes, so a value with quotes or newlines cannot
// break the YAML. A replaced value is not scanned again.
func substitute(v any, getenv func(string) (string, bool)) (any, error) {
	switch t := v.(type) {
	case string:
		var missing []string
		out := placeholder.ReplaceAllStringFunc(t, func(m string) string {
			name := m[2 : len(m)-1]
			val, ok := getenv(name)
			if !ok {
				missing = append(missing, name)
				return m
			}
			return val
		})
		if len(missing) > 0 {
			return nil, fmt.Errorf("environment variable %s is not set", strings.Join(missing, ", "))
		}
		return out, nil
	case map[string]any:
		for k, e := range t {
			r, err := substitute(e, getenv)
			if err != nil {
				return nil, err
			}
			t[k] = r
		}
		return t, nil
	case []any:
		for i, e := range t {
			r, err := substitute(e, getenv)
			if err != nil {
				return nil, err
			}
			t[i] = r
		}
		return t, nil
	}
	return v, nil
}

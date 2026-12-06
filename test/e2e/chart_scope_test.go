//go:build e2e

// SPDX-License-Identifier: MIT

package e2e_test

import (
	"os/exec"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Chart `scope: namespace`: one release per namespace, under the same
// release name, with nothing outside its namespace. Two are installed beside
// the standing release so that a fixed-name cluster object, which Helm lets
// only one release own, would fail the second install.
var _ = Describe("Chart scope namespace", Ordered, func() {
	// `go test` runs in test/e2e.
	const chart = "../../deploy/helm/alitellm-operator"
	const release = "alitellm-operator"
	namespaces := []string{"scope-a", "scope-b"}

	// canI answers "yes" or "no"; `kubectl auth can-i` exits 1 on "no".
	canI := func(ns, verb, resource, inNS string) string {
		out, _ := exec.Command("kubectl", "auth", "can-i", verb, resource,
			"--as", "system:serviceaccount:"+ns+":"+release, "-n", inNS).CombinedOutput()
		return strings.TrimSpace(string(out))
	}

	// The namespaces stay: a re-run on the kept cluster would otherwise meet
	// them Terminating.
	AfterAll(func() {
		for _, ns := range namespaces {
			_ = exec.Command("helm", "uninstall", release, "-n", ns, "--wait").Run()
		}
	})

	It("installs one release per namespace, each confined to it", func() {
		for _, ns := range namespaces {
			out, err := exec.Command("helm", "upgrade", "--install", release, chart,
				"-n", ns, "--create-namespace",
				"--set", "scope=namespace",
				"--set", "image.repo=alitellm-operator",
				"--set", "image.tag=e2e",
				"--set", "image.pullPolicy=Never",
				"--wait", "--timeout", "120s").CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "helm install in %s: %s", ns, out)
		}

		// No cluster-scoped object belongs to either release.
		out, err := exec.Command("kubectl", "get", "clusterrole,clusterrolebinding,crd",
			"-o", `jsonpath={range .items[*]}{.metadata.annotations.meta\.helm\.sh/release-namespace}{"\n"}{end}`).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "out=%s", out)
		for _, owner := range strings.Fields(string(out)) {
			Expect(namespaces).NotTo(ContainElement(owner), "a cluster-scoped object belongs to the release in %s", owner)
		}

		// Each operator reaches ToolHive objects and key Secrets in its own
		// namespace and in no other.
		const other = "dev"
		for _, ns := range namespaces {
			Expect(canI(ns, "create", "secrets", ns)).To(Equal("yes"))
			Expect(canI(ns, "list", "mcpservers.toolhive.stacklok.dev", ns)).To(Equal("yes"))
			Expect(canI(ns, "create", "secrets", other)).To(Equal("no"))
			Expect(canI(ns, "list", "mcpservers.toolhive.stacklok.dev", other)).To(Equal("no"))
		}
	})
})

package npd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Azure/AKSFlexNode/pkg/config"
	"github.com/Azure/unbounded/pkg/agent/goalstates"
)

// TestStartWiresCanonicalKubeletKubeconfigPath guards against the historical
// doubled-segment typo ("/var/lib/kubelet/kubelet/kubeconfig"), which made
// node-problem-detector panic on every flex node:
//
//	panic: stat /var/lib/kubelet/kubelet/kubeconfig: no such file or directory
//
// The kubelet writes its kubeconfig to /var/lib/kubelet/kubeconfig (the
// canonical path is goalstates.KubeletKubeconfigPath), so NPD must point there.
func TestStartWiresCanonicalKubeletKubeconfigPath(t *testing.T) {
	const want = "/var/lib/kubelet/kubeconfig"

	if goalstates.KubeletKubeconfigPath != want {
		t.Fatalf("canonical KubeletKubeconfigPath = %q, want %q",
			goalstates.KubeletKubeconfigPath, want)
	}

	cfg := &config.Config{}
	cfg.Node.Kubelet.ServerURL = "https://example.hcp.westus.azmk8s.io:443"

	task, ok := Start(cfg, nil, "/tmp/machine", "kube1").(*startTask)
	if !ok {
		t.Fatalf("Start did not return *startTask")
	}

	if task.kubeconfigPath != want {
		t.Fatalf("kubeconfigPath = %q, want %q", task.kubeconfigPath, want)
	}
	if strings.Contains(task.kubeconfigPath, "kubelet/kubelet") {
		t.Fatalf("kubeconfigPath has doubled 'kubelet' segment: %q", task.kubeconfigPath)
	}
}

// TestServiceTemplateRendersKubeconfigInAuthParam verifies the kubeconfig path
// lands in the rendered NPD systemd unit's ExecStart auth parameter, and that
// the buggy doubled path never appears.
func TestServiceTemplateRendersKubeconfigInAuthParam(t *testing.T) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, map[string]any{
		"NPDBinaryPath":  npdBinaryPath,
		"APIServerURL":   "https://example.hcp.westus.azmk8s.io:443",
		"KubeconfigPath": goalstates.KubeletKubeconfigPath,
		"NPDConfigPath":  npdConfigPath,
	}); err != nil {
		t.Fatalf("render npd service template: %v", err)
	}

	rendered := buf.String()
	if !strings.Contains(rendered, "auth=/var/lib/kubelet/kubeconfig") {
		t.Fatalf("rendered unit missing correct auth kubeconfig path:\n%s", rendered)
	}
	if strings.Contains(rendered, "kubelet/kubelet") {
		t.Fatalf("rendered unit contains doubled 'kubelet' segment:\n%s", rendered)
	}
}

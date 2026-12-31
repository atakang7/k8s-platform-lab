package main

import (
	"errors"
	"fmt"

	admissionv1 "k8s.io/api/admission/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
)

// Admission policy: Deployments must set non-zero CPU and memory requests on
// every container and init container. No HTTP concerns here.

var (
	runtimeScheme = runtime.NewScheme()
	codecs        = serializer.NewCodecFactory(runtimeScheme)
	deserializer  = codecs.UniversalDeserializer()

	deploymentResource = metav1.GroupVersionResource{
		Group:    "apps",
		Version:  "v1",
		Resource: "deployments",
	}
)

func init() {
	utilruntime.Must(admissionv1.AddToScheme(runtimeScheme))
	utilruntime.Must(appsv1.AddToScheme(runtimeScheme))
}

func validateAdmissionRequest(request *admissionv1.AdmissionRequest) (bool, string, error) {
	if request.Resource != deploymentResource || request.SubResource != "" {
		return false, "", fmt.Errorf(
			"unsupported admission resource %s/%s/%s subresource %q",
			request.Resource.Group,
			request.Resource.Version,
			request.Resource.Resource,
			request.SubResource,
		)
	}

	if request.Operation != admissionv1.Create && request.Operation != admissionv1.Update {
		return false, "", fmt.Errorf("unsupported admission operation %q", request.Operation)
	}

	if len(request.Object.Raw) == 0 {
		return false, "", errors.New("admission object is empty")
	}

	return validateDeployment(request.Object.Raw)
}

func validateDeployment(raw []byte) (bool, string, error) {
	var deployment appsv1.Deployment
	if _, _, err := deserializer.Decode(raw, nil, &deployment); err != nil {
		return false, "", fmt.Errorf("decode Deployment: %w", err)
	}

	if allowed, reason := validateContainers("container", deployment.Spec.Template.Spec.Containers); !allowed {
		return false, reason, nil
	}
	if allowed, reason := validateContainers("init container", deployment.Spec.Template.Spec.InitContainers); !allowed {
		return false, reason, nil
	}

	return true, "", nil
}

func validateContainers(kind string, containers []corev1.Container) (bool, string) {
	for _, container := range containers {
		requests := container.Resources.Requests
		cpu, hasCPU := requests[corev1.ResourceCPU]
		memory, hasMemory := requests[corev1.ResourceMemory]

		if !hasCPU || cpu.IsZero() || !hasMemory || memory.IsZero() {
			return false, fmt.Sprintf(
				"%s %q must specify non-zero CPU and memory requests",
				kind,
				container.Name,
			)
		}
	}

	return true, ""
}

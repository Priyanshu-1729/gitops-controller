package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ApplicationSpec defines desired state
type ApplicationSpec struct {
	RepoURL         string `json:"repoURL"`
	Path            string `json:"path"`
	TargetNamespace string `json:"targetNamespace"`
}

// ApplicationStatus defines observed state
type ApplicationStatus struct {
	SyncStatus string `json:"syncStatus,omitempty"`
}

// Application is the Schema for the applications API
type Application struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ApplicationSpec   `json:"spec,omitempty"`
	Status ApplicationStatus `json:"status,omitempty"`
}

// ApplicationList contains a list of Application
type ApplicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Application `json:"items"`
}

/*
DeepCopyObject implementations
(these are normally code-generated)
*/

func (in *Application) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(Application)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	return out
}

func (in *ApplicationList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ApplicationList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]Application, len(in.Items))
		copy(out.Items, in.Items)
	}
	return out
}

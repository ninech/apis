package v1alpha1

import (
	runtimev1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	meta "github.com/ninech/apis/meta/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"slices"
)

const (
	Rocky9 OperatingSystem = "rocky9"
	// Ubuntu LTS
	// http://releases.ubuntu.com/
	Ubuntu26_04 OperatingSystem = "ubuntu26.04"
	Ubuntu24_04 OperatingSystem = "ubuntu24.04"
	Ubuntu22_04 OperatingSystem = "ubuntu22.04"
	Ubuntu20_04 OperatingSystem = "ubuntu20.04"
	Ubuntu18_04 OperatingSystem = "ubuntu18.04"
	// Debian
	// https://www.debian.org/releases/
	Debian13 OperatingSystem = "debian13"
	Debian12 OperatingSystem = "debian12"
	Debian11 OperatingSystem = "debian11"
	// Alpine
	// https://alpinelinux.org/releases/
	AlpineStable OperatingSystem = "alpine-stable"
)

var (
	// CloudVirtualMachineOperatingSystems lists all cloud VM operating systems.
	CloudVirtualMachineOperatingSystems = []CloudVirtualMachineOS{CloudVirtualMachineOS(Ubuntu20_04), CloudVirtualMachineOS(Ubuntu22_04), CloudVirtualMachineOS(Ubuntu24_04), CloudVirtualMachineOS(Ubuntu26_04), CloudVirtualMachineOS(Rocky9), CloudVirtualMachineOS(Debian12), CloudVirtualMachineOS(Debian13)}
	// MachineTypeNineStandard1 is a VM running on Nine Infrastructure with:
	// 1 CPU Cores
	// 4GB RAM
	MachineTypeNineStandard1 = MachineType{name: "nine-standard-1", cpu: 1, memory: resource.MustParse("4Gi")}
	// MachineTypeNineStandard2 is a VM running on Nine Infrastructure with:
	// 2 CPU Cores
	// 8GB RAM
	MachineTypeNineStandard2 = MachineType{name: "nine-standard-2", cpu: 2, memory: resource.MustParse("8Gi")}
	// MachineTypeNineStandard4 is a VM running on Nine Infrastructure with:
	// 4 CPU Cores
	// 16GB RAM
	MachineTypeNineStandard4 = MachineType{name: "nine-standard-4", cpu: 4, memory: resource.MustParse("16Gi")}
	// MachineTypeNineStandard8 is a VM running on Nine Infrastructure with:
	// 8 CPU Cores
	// 32GB RAM
	MachineTypeNineStandard8 = MachineType{name: "nine-standard-8", cpu: 8, memory: resource.MustParse("32Gi")}
	// MachineTypeHighMem2 is a VM running on Nine Infrastructure with:
	// 2 CPU Cores
	// 16GB RAM
	MachineTypeNineHighMem2 = MachineType{name: "nine-highmem-2", cpu: 2, memory: resource.MustParse("16Gi")}
	// MachineTypeHighMem4 is a VM running on Nine Infrastructure with:
	// 4 CPU Cores
	// 32GB RAM
	MachineTypeNineHighMem4 = MachineType{name: "nine-highmem-4", cpu: 4, memory: resource.MustParse("32Gi")}
	// MachineTypeNineHighMem8 is a VM running on Nine Infrastructure with:
	// 8 CPU Cores
	// 64GB RAM
	MachineTypeNineHighMem8 = MachineType{name: "nine-highmem-8", cpu: 8, memory: resource.MustParse("64Gi")}
	// MachineTypeHighCPU2 is a VM running on Nine Infrastructure with:
	// 2 CPU Cores
	// 4GB RAM
	MachineTypeNineHighCPU2 = MachineType{name: "nine-highcpu-2", cpu: 2, memory: resource.MustParse("4Gi")}
	// MachineTypeHighCPU4 is a VM running on Nine Infrastructure with:
	// 4 CPU Cores
	// 8GB RAM
	MachineTypeNineHighCPU4 = MachineType{name: "nine-highcpu-4", cpu: 4, memory: resource.MustParse("8Gi")}
	// MachineTypeHighCPU8 is a VM running on Nine Infrastructure with:
	// 8 CPU Cores
	// 16GB RAM
	MachineTypeNineHighCPU8 = MachineType{name: "nine-highcpu-8", cpu: 8, memory: resource.MustParse("16Gi")}
	// MachineTypeNineDBXS is a VM running on Nine Infrastructure with:
	// 2 CPU Cores
	// 4GB RAM
	MachineTypeNineDBXS = MachineType{name: "nine-db-xs", cpu: 2, memory: resource.MustParse("4Gi")}
	// MachineTypeNineDBS is a VM running on Nine Infrastructure with:
	// 4 CPU Cores
	// 8GB RAM
	MachineTypeNineDBS = MachineType{name: "nine-db-s", cpu: 4, memory: resource.MustParse("8Gi")}
	// MachineTypeNineDBM is a VM running on Nine Infrastructure with:
	// 4 CPU Cores
	// 12GB RAM
	MachineTypeNineDBM = MachineType{name: "nine-db-m", cpu: 4, memory: resource.MustParse("12Gi")}
	// MachineTypeNineDBL is a VM running on Nine Infrastructure with:
	// 6 CPU Cores
	// 16GB RAM
	MachineTypeNineDBL = MachineType{name: "nine-db-l", cpu: 6, memory: resource.MustParse("16Gi")}
	// MachineTypeNineDBXL is a VM running on Nine Infrastructure with:
	// 8 CPU Cores
	// 24GB RAM
	MachineTypeNineDBXL = MachineType{name: "nine-db-xl", cpu: 8, memory: resource.MustParse("24Gi")}
	// MachineTypeNineDBXXL is a VM running on Nine Infrastructure with:
	// 10 CPU Cores
	// 32GB RAM
	MachineTypeNineDBXXL = MachineType{name: "nine-db-xxl", cpu: 10, memory: resource.MustParse("32Gi")}
	// MachineTypeNineSearchXS is a machine with:
	// 2 CPU Cores
	// 2GB RAM
	// 10GB Storage
	MachineTypeNineSearchXS = MachineType{name: "nine-search-xs", cpu: 2, memory: resource.MustParse("2Gi"), storage: resource.MustParse("10Gi"), disableBoundsCheck: true}
	// MachineTypeNineSearchS is a machine with:
	// 2 CPU Cores
	// 4GB RAM
	// 20GB Storage
	MachineTypeNineSearchS = MachineType{name: "nine-search-s", cpu: 2, memory: resource.MustParse("4Gi"), storage: resource.MustParse("20Gi")}
	// MachineTypeNineSearchM is a machine with:
	// 4 CPU Cores
	// 8GB RAM
	// 60GB Storage
	MachineTypeNineSearchM = MachineType{name: "nine-search-m", cpu: 4, memory: resource.MustParse("8Gi"), storage: resource.MustParse("60Gi")}
	// MachineTypeNineSearchL is a machine with:
	// 4 CPU Cores
	// 16GB RAM
	// 120GB Storage
	MachineTypeNineSearchL = MachineType{name: "nine-search-l", cpu: 4, memory: resource.MustParse("16Gi"), storage: resource.MustParse("120Gi")}
	// MachineTypeNineSearchXL is a machine with:
	// 8 CPU Cores
	// 32GB RAM
	// 200GB Storage
	MachineTypeNineSearchXL = MachineType{name: "nine-search-xl", cpu: 8, memory: resource.MustParse("32Gi"), storage: resource.MustParse("200Gi")}
	// MachineTypeNineSmall1 is a VM running on Nine Infrastructure with:
	// 1 CPU Cores
	// 2GB RAM
	MachineTypeNineSmall1 = MachineType{name: "nine-small-1", cpu: 1, memory: resource.MustParse("2Gi")}
	// MachineTypes is a list of all machine types.
	MachineTypes = slices.Concat([]MachineType{MachineTypeNineStandard1, MachineTypeNineStandard2, MachineTypeNineStandard4, MachineTypeNineStandard8, MachineTypeNineHighMem2, MachineTypeNineHighMem4, MachineTypeNineHighMem8, MachineTypeNineHighCPU2, MachineTypeNineHighCPU4, MachineTypeNineHighCPU8, MachineTypeNineSmall1}, MachineTypesDB, []MachineType{MachineTypeNineSearchXS, MachineTypeNineSearchS, MachineTypeNineSearchM, MachineTypeNineSearchL, MachineTypeNineSearchXL})
	// MachineTypesDB is a list of all database machine types.
	MachineTypesDB = []MachineType{MachineTypeNineDBXS, MachineTypeNineDBS, MachineTypeNineDBM, MachineTypeNineDBL, MachineTypeNineDBXL, MachineTypeNineDBXXL}
	// DefaultMachineTypeBounds are the default bounds in which all machine
	// types must fit.
	DefaultMachineTypeBounds = MachineTypeBounds{MinCPU: resource.MustParse("1"), MaxCPU: resource.MustParse("24"), MinMemory: resource.MustParse("2Gi"), MaxMemory: resource.MustParse("64Gi"), MinMemCPURatio: 2.0, MaxMemCPURatio: 8.0}
)

// CloudVirtualMachine is a virtual machine instance providing flexible scaling and a
// variety of Linux distributions.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="POWERSTATE",type="string",JSONPath=".status.atProvider.powerState"
// +kubebuilder:printcolumn:name="IP",type="string",JSONPath=".status.atProvider.ipAddress"
// +kubebuilder:printcolumn:name="FQDN",type="string",JSONPath=".status.atProvider.fqdn"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:resource:shortName=cloudvm
// +kubebuilder:object:root=true
type CloudVirtualMachine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CloudVirtualMachineSpec   `json:"spec"`
	Status            CloudVirtualMachineStatus `json:"status,omitempty"`
}

// CloudVirtualMachineList contains a list of CloudVirtualMachines
// +kubebuilder:object:root=true
type CloudVirtualMachineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CloudVirtualMachine `json:"items"`
}

// CloudVirtualMachineSpec defines the desired state of a cloud VM.
type CloudVirtualMachineSpec struct {
	runtimev1.ResourceSpec `json:",inline"`
	ForProvider            CloudVirtualMachineParameters `json:"forProvider"`
}

// CloudVirtualMachineParameters are the configurable fields of a CloudVirtualMachine.
type CloudVirtualMachineParameters struct {
	// MachineType defines the sizing of the Cloud VM. Cannot be changed while
	// the VM is running unless allowStoppingForUpdate is set.
	// +optional
	// +kubebuilder:default:=nine-standard-1
	MachineType MachineType `json:"machineType,omitempty"`
	// Location specifies in which datacenter the VM will be spawned.
	// Needs to match the available MachineTypes in that datacenter.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Location is immutable after creation"
	Location meta.LocationName `json:"location"`
	// Hostname allows to set the hostname explicitly. If unset, the name
	// of the resource will be used as the hostname. This does not affect
	// the DNS name.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Hostname is immutable after creation"
	// +kubebuilder:default:=""
	// +optional
	Hostname string `json:"hostname,omitempty"`
	// OS which should be used to boot the VM.
	// +optional
	// +kubebuilder:default:=ubuntu24.04
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="OS is immutable after creation"
	OS CloudVirtualMachineOS `json:"os,omitempty"`
	// BootDisk that will be used to boot the VM from.
	// +optional
	// +kubebuilder:default:={name:"root",size:"20Gi"}
	BootDisk *Disk `json:"bootDisk,omitempty"`
	// Disks specifies which additional disks to mount to the machine.
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	Disks []Disk `json:"disks,omitempty"`
	// PowerState specifies the power state of the cloud VM. A value of
	// "On" turns the VM on, shutdown sends an ACPI signal to the VM to
	// perform a clean shutdown and off forces the power off immediately.
	// +optional
	// +kubebuilder:default:="on"
	// +kubebuilder:validation:Enum=on;shutdown;off
	PowerState VirtualMachinePowerState `json:"powerState,omitempty"`
	// PublicKeys specifies the SSH Public Keys that can be used to connect to
	// the VM as root. The keys are expected to be in SSH format as defined in
	// RFC4253.
	// +optional
	// +kubebuilder:default:={}
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Public Key is immutable after creation"
	PublicKeys []string `json:"publicKeys,omitempty"`
	// CloudConfig allows to pass custom cloud config data (https://cloudinit.readthedocs.io/en/latest/topics/format.html#cloud-config-data)
	// to the cloud VM. If a CloudConfig is passed, the PublicKey parameter is ignored.
	// +optional
	// +kubebuilder:default:=""
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Cloud Config is immutable after creation"
	CloudConfig string `json:"cloudConfig,omitempty"`
	// Rescue configures booting into a rescue live-OS for fixing a VM that is
	// in an unbootable state.
	Rescue *CloudVirtualMachineRescue `json:"rescue,omitempty"`
	// AllowStoppingForUpdate allows the VM to be automatically stopped when a
	// change requires stopping such as changing the machineType.
	// +optional
	// +kubebuilder:default:=false
	AllowStoppingForUpdate bool `json:"allowStoppingForUpdate"`
	// ReverseDNS allows to set the reverse DNS entry.
	// +optional
	ReverseDNS string `json:"reverseDNS,omitempty"`
}

// MachineType is a name for a particular machine sizing.
// +kubebuilder:validation:Type:=string
type MachineType struct {
	name               string
	custom             bool
	cpu                uint16
	memory             resource.Quantity
	storage            resource.Quantity
	disableBoundsCheck bool
}

// CloudVirtualMachineOS is an operating system for a cloud VM.
// +kubebuilder:validation:Enum=ubuntu20.04;ubuntu22.04;ubuntu24.04;ubuntu26.04;rocky9;debian12;debian13
// +nine:public:definition
type CloudVirtualMachineOS OperatingSystem

// Disk describes a Disk that can be attached to a VM.
type Disk struct {
	// Name specifies the name of the disk. Used to identify a disk, changing
	// the name of a disk means the old disk will be deleted and a new one
	// will be created.
	Name string `json:"name"`
	// Size specifies the disk size.
	Size resource.Quantity `json:"size"`
}
type VirtualMachinePowerState string
type CloudVirtualMachineRescue struct {
	// Enable enables booting into rescue. This will trigger an immediate
	// reboot of the VM into a rescue live-OS. Set this to false to configure
	// boot from the root disk again.
	Enabled bool `json:"enabled"`
	// PublicKeys specifies additional SSH Public Keys that can be used to
	// connect to the rescue OS as root. The keys are expected to be in SSH
	// format as defined in RFC4253. If not specified, just the PublicKeys
	// from the parameters will be used.
	PublicKeys []string `json:"publicKeys,omitempty"`
}

// CloudVirtualMachineStatus represents the observed state of a cloud VM.
type CloudVirtualMachineStatus struct {
	runtimev1.ResourceStatus `json:",inline"`
	AtProvider               CloudVirtualMachineObservation `json:"atProvider"`
}

// CloudVirtualMachineObservation are the observable fields of a cloud VM.
type CloudVirtualMachineObservation struct {
	// IPAddress is the public IPAddress for the VM.
	IPAddress string `json:"ipAddress,omitempty"`
	// PowerState indicates the observed power state of the VM.
	PowerState VirtualMachinePowerState `json:"powerState,omitempty"`
	// FQDN is the fully qualified domain name at which the VM is reachable at.
	FQDN string `json:"fqdn,omitempty"`
	// ReverseDNS is the current set reverse DNS for this cloud virtual machine.
	// +optional
	ReverseDNS string `json:"reverseDNS,omitempty"`
	// UUID of the underlying virtual machine.
	UUID string `json:"uuid,omitempty"`
	// Status of all our child resources.
	meta.ChildResourceStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// ClusterData provides cluster information of the referenced KubernetesCluster resource.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster
type ClusterData struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ClusterDataSpec   `json:"spec"`
	Status            ClusterDataStatus `json:"status,omitempty"`
}

// ClusterDataList contains a list of ClusterData resources.
// +kubebuilder:object:root=true
type ClusterDataList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterData `json:"items"`
}

// ClusterDataSpec defines the desired state of ClusterData resource.
type ClusterDataSpec struct {
	runtimev1.ResourceSpec `json:",inline"`
	ForProvider            ClusterDataParameters `json:"forProvider"`
}

// ClusterDataParameters are the configurable fields of a ClusterData resource.
type ClusterDataParameters struct {
	// ClusterReference selects the KubernetesCluster of which the cluster
	// data should be exposed
	ClusterReference meta.Reference `json:"clusterReference"`
}

// ClusterDataStatus represents the observed state of a ClusterData resource.
type ClusterDataStatus struct {
	runtimev1.ResourceStatus `json:",inline"`
	AtProvider               ClusterDataObservation `json:"atProvider"`
}

// ClusterDataObservation are the observable fields of a ClusterData resource.
type ClusterDataObservation struct {
	// APIEndpoint is the URL under which the Kubernetes API is reachable at.
	// +optional
	APIEndpoint string `json:"apiEndpoint,omitempty"`
	// APICACert is the base64 encoded ca certificate of the kube-apiserver
	// +optional
	APICACert string `json:"apiCACert,omitempty"`
}

// Keda deploys Keda to a KubernetesCluster.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Namespaced,path=kedas
// +kubebuilder:object:root=true
type Keda struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              KedaSpec   `json:"spec"`
	Status            KedaStatus `json:"status,omitempty"`
}

// KedaList contains a list of Keda instances
// +kubebuilder:object:root=true
type KedaList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Keda `json:"items"`
}

// A KedaSpec defines the desired state of a Keda instance.
type KedaSpec struct {
	runtimev1.ResourceSpec `json:",inline"`
	ForProvider            KedaParameters `json:"forProvider"`
}

// KedaParameters are the configurable fields of a Keda instance.
type KedaParameters struct {
	// Cluster is the cluster where the keda should be deployed
	// to.
	Cluster meta.LocalReference `json:"cluster"`
}

// A KedaStatus represents the observed state of a Keda instance.
type KedaStatus struct {
	runtimev1.ResourceStatus `json:",inline"`
	AtProvider               KedaObservation `json:"atProvider"`
}

// KedaObservation are the observable fields of a Keda instance.
type KedaObservation struct {
	// Status of all our child resources.
	meta.ChildResourceStatus `json:",inline"`
	meta.ReferenceStatus     `json:",inline"`
}

// KubernetesCluster is a fully managed Kubernetes cluster.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="API_READY",type="string",JSONPath=".status.atProvider.apiReady"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="VERSION",type="string",JSONPath=".status.atProvider.kubernetesVersion"
// +kubebuilder:resource:scope=Namespaced,shortName=kc
// +kubebuilder:object:root=true
type KubernetesCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              KubernetesClusterSpec   `json:"spec"`
	Status            KubernetesClusterStatus `json:"status,omitempty"`
}

// KubernetesClusterList contains a list of KubernetesClusters.
// +kubebuilder:object:root=true
type KubernetesClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KubernetesCluster `json:"items"`
}

// A KubernetesClusterSpec defines the desired state of a KubernetesCluster.
type KubernetesClusterSpec struct {
	runtimev1.ResourceSpec `json:",inline"`
	ForProvider            KubernetesClusterParameters `json:"forProvider"`
}

// KubernetesClusterParameters are the configurable fields of a KubernetesCluster.
type KubernetesClusterParameters struct {
	// Location of the KubernetesCluster.
	Location meta.LocationName `json:"location"`
	// NKE represents a KubernetesCluster in Nine's datacentres.
	// +optional
	NKE *NKEClusterSettings `json:"nke,omitempty"`
	// VCluster is a virtual KubernetesCluster running on top of NKE.
	// Experimental and should only be used for development and testing.
	// +optional
	VCluster *VClusterSettings `json:"vcluster,omitempty"`
	// +listType:="map"
	// +listMapKey:="name"
	NodePools []NodePool `json:"nodePools"`
	// ScrapeConfigurations allows to overwrite which metrics of this cluster are scraped
	// by certain Prometheus instances
	// +optional
	ScrapeConfigurations *KubernetesClusterScrapeConfiguration `json:"scrapeConfiguration,omitempty"`
}

// NKEClusterSettings defines additional fields that a nine KubernetesCluster
// can have.
type NKEClusterSettings struct {
	// StaticEgress defines settings for the static egress feature
	// +optional
	StaticEgress StaticEgress `json:"staticEgress"`
	// AuditLog configures audit logging.
	// +optional
	AuditLog AuditLogConfiguration `json:"auditLog"`
	// ContainerRegistries can be used to preconfigure the referenced
	// Registries in the NKE cluster. Pulling images from these registries
	// will then work without using image pull secrets.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +listMapKey=namespace
	// +listMapKey=group
	// +listMapKey=kind
	ContainerRegistries []meta.TypedReference `json:"containerRegistries"`
	// VerticalPodAutoscaler configures the vertical pod autoscaler for this
	// cluster.
	// +optional
	VerticalPodAutoscaler *VerticalPodAutoscalerCustomerSettings `json:"verticalPodAutoscaler,omitempty"`
}
type StaticEgress struct {
	// Enabled defines if the static egress feature should be enabled or
	// disabled
	// +optional
	// +kubebuilder:default:=false
	Enabled bool `json:"enabled"`
}
type AuditLogConfiguration struct {
	// Targets to send the audit log to. The only supported target is Loki.
	// +kubebuilder:validation:MaxItems=1
	// +kubebuilder:validation:MinItems=0
	Targets []AuditLogTarget `json:"targets,omitempty"`
}
type AuditLogTarget struct {
	meta.LocalTypedReference `json:",inline"`
}

// VerticalPodAutoscalerCustomerSettings are the vertical pod autoscaler
// settings the user can configure for a KubernetesCluster
type VerticalPodAutoscalerCustomerSettings struct {
	// Mode controls the vertical pod autoscaler for this cluster: Disabled
	// turns it off, RecommendOnly only shows suggested CPU/memory values
	// without automatically changing anything, and Enabled fully enables it.
	// +optional
	// +kubebuilder:default:="Disabled"
	// +kubebuilder:validation:Enum:=Disabled;RecommendOnly;Enabled
	Mode VerticalPodAutoscalerMode `json:"mode,omitempty"`
}
type VerticalPodAutoscalerMode string

// VClusterSettings defines additional fields that a nine KubernetesCluster
// based on VCluster can have.
type VClusterSettings struct {
	// Version specifies the Kubernetes version that will be used for this
	// cluster, e.g. "1.34". The patch version cannot be specified and the
	// latest supported one will be used.
	// +optional
	// +kubebuilder:default:="1.35"
	// +kubebuilder:validation:Enum:="1.26";"1.27";"1.28";"1.29";"1.30";"1.31";"1.32";"1.33";"1.34";"1.35"
	// +kubebuilder:validation:XValidation:message="downgrade is not allowed",rule="double(self) >= double(oldSelf)"
	// +kubebuilder:validation:XValidation:message="only one minor upgrade is allowed",rule="double(self) - double(oldSelf) < 0.02"
	Version string `json:"version,omitempty"`
}

// NodePool configures a pool of nodes which are added to the cluster.
// +kubebuilder:validation:XValidation:rule="self.maxNodes >= self.minNodes",message="maxNodes must be greater than or equal to minNodes"
type NodePool struct {
	// Name of the node pool. Changing this results in a new rollout of all
	// nodes in the pool.
	Name string `json:"name"`
	// MinNodes describes the lower bound of nodes in this pool. If MinNodes
	// == MaxNodes, autoscaling is disabled.
	// +kubebuilder:validation:Minimum=0
	MinNodes int `json:"minNodes"`
	// MaxNodes describes the upper bound of nodes in this pool. If MinNodes
	// == MaxNodes, autoscaling is disabled.
	// +kubebuilder:validation:Minimum=0
	MaxNodes int `json:"maxNodes"`
	// Labels specifies the node labels. Changing this results in a new
	// rollout of all nodes in the pool.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// Annotations specifies the node annotations. Changing this results in a
	// new rollout of all nodes in the pool.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// Taints specifies the node taints. Changing this results in a new
	// rollout of all nodes in the pool.
	// +optional
	Taints []corev1.Taint `json:"taints,omitempty"`
	// MachineType identifies the machine sizing. Changing this results in a
	// new rollout of all nodes in the pool.
	MachineType MachineType `json:"machineType"`
	// DiskSize specifies the size of the disk for the nodes in this pool.
	// Changing this results in a new rollout of all nodes in the pool.
	// Allowed range is 20Gi - 100Gi.
	// +kubebuilder:default:="20Gi"
	// +optional
	DiskSize *resource.Quantity `json:"diskSize,omitempty"`
}
type KubernetesClusterScrapeConfiguration struct {
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	NodeExporter []meta.ScrapeConfig `json:"nodeExporter,omitempty"`
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	KubeStateMetrics []meta.ScrapeConfig `json:"kubeStateMetrics,omitempty"`
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	KubeletCAdvisor []meta.ScrapeConfig `json:"kubeletCAdvisor,omitempty"`
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	Kubelet []meta.ScrapeConfig `json:"kubelet,omitempty"`
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	Velero []meta.ScrapeConfig `json:"velero,omitempty"`
	// +listType:="map"
	// +listMapKey:="name"
	// +optional
	CertManager []meta.ScrapeConfig `json:"certManager,omitempty"`
}

// A KubernetesClusterStatus represents the observed state of a KubernetesCluster.
type KubernetesClusterStatus struct {
	runtimev1.ResourceStatus `json:",inline"`
	AtProvider               KubernetesClusterObservation `json:"atProvider,omitempty"`
}

// KubernetesClusterObservation are the observable fields of a KubernetesCluster.
type KubernetesClusterObservation struct {
	ClusterObservation `json:",inline"`
	// KubernetesVersion is the version of Kubernetes that this cluster is running.
	KubernetesVersion string `json:"kubernetesVersion,omitempty"`
	// APIReady indicates if the API is ready for consumption.
	// +optional
	APIReady bool `json:"apiReady"`
	// VCluster exposes vcluster specific status fields.
	// +optional
	VCluster *VClusterSpecificStatus `json:"vcluster,omitempty"`
	// ReferenceStatus contains reference errors
	meta.ReferenceStatus `json:",inline"`
}

// ClusterObservation are the observable fields of a Cluster.
type ClusterObservation struct {
	// APIEndpoint is the URL under which the Kubernetes API is reachable at.
	APIEndpoint string `json:"apiEndpoint,omitempty"`
	// APICACert is the base64 encoded ca certificate of the kube-apiserver
	APICACert string `json:"apiCACert,omitempty"`
	// OIDCClientID is the client ID for the OIDC login flow to this cluster.
	OIDCClientID string `json:"oidcClientID,omitempty"`
	// OIDCIssuerURL is the issuer URL for the OIDC login flow to this cluster.
	OIDCIssuerURL string `json:"oidcIssuerURL,omitempty"`
	// KubernetesVersion is the version of Kubernetes that this cluster is running.
	KubernetesVersion string `json:"kubernetesVersion,omitempty"`
	// NodePools lists the name of the node pools plus their associated status.
	NodePools map[string]NodePoolStatus `json:"nodePools,omitempty"`
	// Status of all our child resources.
	meta.ChildResourceStatus `json:",inline"`
}
type NodePoolStatus struct {
	// NumNodes describes the current number of nodes in the node pool.
	NumNodes int `json:"numNodes"`
	// MachineType shows the current machine type of the node pool.
	MachineType *MachineType `json:"machineType,omitempty"`
	// DiskSize shows the current disk size of the node pool.
	DiskSize *resource.Quantity `json:"diskSize,omitempty"`
}
type VClusterSpecificStatus struct {
	// DefaultIngress that Ingress objects within the vcluster can use.
	DefaultIngress VClusterIngress `json:"defaultIngress"`
}
type VClusterIngress struct {
	// Host is the fully qualified hostname that points to the Ingress
	// Loadbalancer.
	Host string `json:"host"`
	// Class is the name of the IngressClass that can be referenced within an
	// Ingress resource.
	Class string `json:"class"`
}

// MachineTypeBounds can be used to limit the min/max and ratio of
// cpu/memory of a custom machine type.
// +kubebuilder:object:generate=false
type MachineTypeBounds struct {
	MinCPU, MaxCPU                 resource.Quantity
	MinMemory, MaxMemory           resource.Quantity
	MinMemCPURatio, MaxMemCPURatio float64
}

// A ManagedServer represents a node managed by Puppet.
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="LOCATION",type="string",JSONPath=".spec.forProvider.location"
// +kubebuilder:printcolumn:name="PLATFORM",type="string",JSONPath=".status.atProvider.platform"
// +kubebuilder:printcolumn:name="OS",type="string",JSONPath=".status.atProvider.os"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:object:root=true
type ManagedServer struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ManagedServerSpec   `json:"spec"`
	Status            ManagedServerStatus `json:"status,omitempty"`
}

// ManagedServerList contains a list of ManagedServers.
// +kubebuilder:object:root=true
type ManagedServerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ManagedServer `json:"items"`
}

// A ManagedServerSpec defines the desired state of a ManagedServer.
type ManagedServerSpec struct {
	runtimev1.ResourceSpec `json:",inline"`
	ForProvider            ManagedServerParameters `json:"forProvider"`
}

// ManagedServerParameters are the fields of a ManagedServer.
type ManagedServerParameters struct {
	// Location is the datacenter of the server.
	Location meta.LocationName `json:"location"`
}

// A ManagedServerStatus represents the observed state of a ManagedServer.
type ManagedServerStatus struct {
	runtimev1.ResourceStatus `json:",inline"`
	AtProvider               ManagedServerObservation `json:"atProvider"`
}

// ManagedServerObservation are the observable fields of a ManagedServer.
type ManagedServerObservation struct {
	// IPAddresses are the primary IPv4 and IPv6 addresses of the server.
	IPAddresses []string `json:"ipAddresses,omitempty"`
	// FQDN is the fully qualified domain name of the server.
	FQDN string `json:"fqdn,omitempty"`
	// Platform is the platform on which the server runs.
	Platform ManagedServerPlatform `json:"platform,omitempty"`
	// OS is the operating system and its major release, e.g. ubuntu24.04.
	OS OperatingSystem `json:"os,omitempty"`
	// Resources are the CPUs, the memory and the disks of the server.
	Resources ManagedServerResources `json:"resources,omitempty"`
}

// ManagedServerPlatform is the platform on which a server runs.
// +kubebuilder:validation:Enum=virtual-v1;virtual-v2;dedicated;unknown
type ManagedServerPlatform string

// OperatingSystem is an Operating System for a VM.
type OperatingSystem string

// ManagedServerResources are the CPUs, the memory and the disks of a server.
type ManagedServerResources struct {
	// CPUs is the number of logical CPUs that the operating system sees.
	CPUs int `json:"cpus,omitempty"`
	// Memory is the memory that the operating system can use, rounded down
	// to MiB. It is usually less than the installed memory.
	Memory *resource.Quantity `json:"memory,omitempty"`
	// Disks are the block devices of the server, sorted by name, for example
	// sda. On a dedicated server, they are the physical drives without RAID
	// or LVM.
	Disks []ManagedServerDisk `json:"disks,omitempty"`
}

// ManagedServerDisk is a block device of a server.
type ManagedServerDisk struct {
	// Name is the name of the device.
	Name string `json:"name"`
	// Size is the size of the device.
	Size resource.Quantity `json:"size"`
}

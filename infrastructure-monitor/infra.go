// Package infra provides infrastructure and container monitoring.
package infra

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/docker"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
	
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// InfrastructureMonitor monitors hosts, containers, and kubernetes clusters
type InfrastructureMonitor struct {
	config        Config
	logger        *slog.Logger
	hosts         map[string]*HostMetrics
	containers    map[string]*ContainerMetrics
	processes     map[string]*ProcessMetrics
	kubernetes    map[string]*KubernetesMetrics
	
	// Clients
	kubeClient    kubernetes.Interface
	
	mu            sync.RWMutex
	
	// Discovery
	discovery     *ResourceDiscovery
	
	// Background workers
	shutdown      chan struct{}
}

// Config configures infrastructure monitoring
type Config struct {
	// Host monitoring
	EnableHostMonitoring     bool
	TrackCPU                 bool
	TrackMemory              bool
	TrackDisk                bool
	TrackNetwork             bool
	TrackProcesses           bool
	
	// Container monitoring
	EnableContainerMonitoring bool
	DockerSocketPath         string
	
	// Kubernetes monitoring
	EnableKubernetesMonitoring bool
	KubeConfig               string
	
	// Collection
	MetricsInterval          time.Duration
	ProcessSampling          bool
	ProcessSamplingRate      float64
	
	// Auto-discovery
	EnableAutoDiscovery      bool
	DiscoveryInterval        time.Duration
}

// HostMetrics represents host-level metrics
type HostMetrics struct {
	Hostname       string
	
	// CPU metrics
	CPUUsage       float64 // percentage
	CPUCores       int
	CPUFrequency   float64 // GHz
	CPUTemp        float64 // Celsius
	
	// Memory metrics
	MemoryTotal    int64 // bytes
	MemoryUsed     int64
	MemoryFree     int64
	MemoryPercent  float64
	
	// Disk metrics
	Disks          map[string]*DiskMetrics
	
	// Network metrics
	Interfaces     map[string]*NetworkMetrics
	
	// System info
	OS             string
	OSVersion      string
	Kernel         string
	Uptime         time.Duration
	LoadAverage    [3]float64
	
	// Process metrics
	ProcessCount   int
	ThreadCount    int
	
	// Metadata
	Timestamp      time.Time
	LastUpdated    time.Time
}

// DiskMetrics represents disk metrics
type DiskMetrics struct {
	Device         string
	Mountpoint     string
	Total          int64
	Used           int64
	Free           int64
	Percent        float64
	IOReads        int64
	IOWrites       int64
	ReadBytes      int64
	WriteBytes     int64
	ReadTime       time.Duration
	WriteTime      time.Duration
}

// NetworkMetrics represents network interface metrics
type NetworkMetrics struct {
	Interface      string
	BytesIn        int64
	BytesOut       int64
	PacketsIn      int64
	PacketsOut     int64
	ErrorsIn       int64
	ErrorsOut      int64
	DroppedIn      int64
	DroppedOut     int64
}

// ProcessMetrics represents a single process
type ProcessMetrics struct {
	PID            int
	Name           string
	User           string
	
	// Resource usage
	CPUPercent     float64
	MemoryBytes    int64
	MemoryPercent  float64
	
	// I/O
	ReadBytes      int64
	WriteBytes     int64
	ReadOps        int64
	WriteOps       int64
	
	// Status
	State          string
	NumThreads     int
	
	Timestamp      time.Time
}

// ContainerMetrics represents container-level metrics
type ContainerMetrics struct {
	ContainerID    string
	ContainerName  string
	Image          string
	Status         string // "running", "stopped", "paused"
	
	// Resource limits
	CPULimit       float64
	MemoryLimit    int64
	
	// Current usage
	CPUUsage       float64
	MemoryUsage    int64
	NetworkIn      int64
	NetworkOut     int64
	
	// Block I/O
	BlockIORead    int64
	BlockIOWrite   int64
	
	// Processes
	ProcessCount   int
	
	// Health
	RestartCount   int
	LastRestartAt  time.Time
	
	Timestamp      time.Time
}

// KubernetesMetrics represents Kubernetes cluster metrics
type KubernetesMetrics struct {
	ClusterName    string
	
	// Cluster info
	Nodes          int
	Pods           int
	Services       int
	
	// Resource allocation
	AllocatedCPU   float64
	AllocatedMemory int64
	
	// Resource capacity
	CapacityCPU    float64
	CapacityMemory int64
	
	// Utilization
	CPUUtilization  float64
	MemoryUtilization float64
	
	// Nodes
	NodesReady     int
	NodesNotReady  int
	
	// Pods
	RunningPods    int
	PendingPods    int
	FailedPods     int
	
	// Storage
	PersistentVolumes int
	StorageUsed    int64
	
	Timestamp      time.Time
}

// ResourceDiscovery discovers resources
type ResourceDiscovery struct {
	monitor        *InfrastructureMonitor
	discoveredAt   time.Time
	lastDiscovery  time.Duration
}

// NewInfrastructureMonitor creates a new infrastructure monitor
func NewInfrastructureMonitor(config Config) (*InfrastructureMonitor, error) {
	if config.MetricsInterval == 0 {
		config.MetricsInterval = 30 * time.Second
	}
	
	if config.DiscoveryInterval == 0 {
		config.DiscoveryInterval = 5 * time.Minute
	}
	
	if config.ProcessSamplingRate == 0 {
		config.ProcessSamplingRate = 0.1
	}
	
	monitor := &InfrastructureMonitor{
		config:       config,
		logger:       slog.New(slog.NewJSONHandler(os.Stdout, nil)),
		hosts:        make(map[string]*HostMetrics),
		containers:   make(map[string]*ContainerMetrics),
		processes:    make(map[string]*ProcessMetrics),
		kubernetes:   make(map[string]*KubernetesMetrics),
		shutdown:     make(chan struct{}),
	}
	
	monitor.discovery = &ResourceDiscovery{monitor: monitor}
	
	// Start background workers
	if config.EnableHostMonitoring {
		go monitor.hostMonitoringWorker()
	}
	
	if config.EnableContainerMonitoring {
		go monitor.containerMonitoringWorker()
	}

	if config.TrackProcesses {
		go monitor.processMonitoringWorker()
	}
	
	if config.EnableAutoDiscovery {
		go monitor.discoveryWorker()
	}

	if config.EnableKubernetesMonitoring {
		// Initialize Kubernetes client
		// If KubeConfig is empty, try in-cluster config or default home config
		loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
		if config.KubeConfig != "" {
			loadingRules.ExplicitPath = config.KubeConfig
		}
		kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, &clientcmd.ConfigOverrides{})
		clientConfig, err := kubeConfig.ClientConfig()
		if err != nil {
			monitor.logger.Error("Failed to build kubernetes config", "error", err)
		} else {
			clientset, err := kubernetes.NewForConfig(clientConfig)
			if err != nil {
				monitor.logger.Error("Failed to create kubernetes client", "error", err)
			} else {
				monitor.kubeClient = clientset
				go monitor.kubernetesMonitoringWorker()
			}
		}
	}
	
	return monitor, nil
}

// kubernetesMonitoringWorker periodically collects kubernetes metrics
func (im *InfrastructureMonitor) kubernetesMonitoringWorker() {
	ticker := time.NewTicker(im.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			im.collectKubernetesMetrics()
		case <-im.shutdown:
			return
		}
	}
}

// collectKubernetesMetrics collects kubernetes cluster metrics
func (im *InfrastructureMonitor) collectKubernetesMetrics() {
	if im.kubeClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	nodes, err := im.kubeClient.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		im.logger.Error("Failed to list nodes", "error", err)
		return
	}

	pods, err := im.kubeClient.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		im.logger.Error("Failed to list pods", "error", err)
		return
	}

	services, err := im.kubeClient.CoreV1().Services("").List(ctx, metav1.ListOptions{})
	if err != nil {
		im.logger.Error("Failed to list services", "error", err)
		return
	}

	// Calculate metrics
	var nodesReady, nodesNotReady int
	var capacityCPU, capacityMem float64
	var allocCPU, allocMem float64

	for _, node := range nodes.Items {
		isReady := false
		for _, condition := range node.Status.Conditions {
			if condition.Type == v1.NodeReady && condition.Status == v1.ConditionTrue {
				isReady = true
				break
			}
		}
		if isReady {
			nodesReady++
		} else {
			nodesNotReady++
		}

		cpu := node.Status.Capacity.Cpu().MilliValue()
		mem := node.Status.Capacity.Memory().Value()
		capacityCPU += float64(cpu) / 1000.0
		capacityMem += float64(mem)
	}

	var runningPods, pendingPods, failedPods int
	for _, pod := range pods.Items {
		switch pod.Status.Phase {
		case v1.PodRunning:
			runningPods++
		case v1.PodPending:
			pendingPods++
		case v1.PodFailed:
			failedPods++
		}
		
		// Approximate allocation based on requests
		for _, container := range pod.Spec.Containers {
			allocCPU += float64(container.Resources.Requests.Cpu().MilliValue()) / 1000.0
			allocMem += float64(container.Resources.Requests.Memory().Value())
		}
	}

	clusterName := "default" // Could be fetched from config or info

	metrics := &KubernetesMetrics{
		ClusterName:     clusterName,
		Nodes:           len(nodes.Items),
		Pods:            len(pods.Items),
		Services:        len(services.Items),
		AllocatedCPU:    allocCPU,
		AllocatedMemory: int64(allocMem),
		CapacityCPU:     capacityCPU,
		CapacityMemory:  int64(capacityMem),
		NodesReady:      nodesReady,
		NodesNotReady:   nodesNotReady,
		RunningPods:     runningPods,
		PendingPods:     pendingPods,
		FailedPods:      failedPods,
		Timestamp:       time.Now(),
	}
	
	if capacityCPU > 0 {
		metrics.CPUUtilization = (allocCPU / capacityCPU) * 100
	}
	if capacityMem > 0 {
		metrics.MemoryUtilization = (allocMem / capacityMem) * 100
	}

	im.mu.Lock()
	defer im.mu.Unlock()
	im.kubernetes[clusterName] = metrics
}

// hostMonitoringWorker periodically collects host metrics
func (im *InfrastructureMonitor) hostMonitoringWorker() {
	ticker := time.NewTicker(im.config.MetricsInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			im.collectHostMetrics()
		case <-im.shutdown:
			return
		}
	}
}

// collectHostMetrics collects host-level metrics
func (im *InfrastructureMonitor) collectHostMetrics() {
	hostname, _ := os.Hostname()
	
	// Collect metrics outside lock to minimize critical section
	vMem, _ := mem.VirtualMemory()
	cpuPercent, _ := cpu.Percent(0, false)
	hostInfo, _ := host.Info()
	loadAvg, _ := load.Avg()
	
	var totalCPU float64
	if len(cpuPercent) > 0 {
		totalCPU = cpuPercent[0]
	}

	diskMap := make(map[string]*DiskMetrics)
	partitions, _ := disk.Partitions(false)
	for _, p := range partitions {
		usage, err := disk.Usage(p.Mountpoint)
		if err == nil {
			diskMap[p.Device] = &DiskMetrics{
				Device:     p.Device,
				Mountpoint: p.Mountpoint,
				Total:      int64(usage.Total),
				Used:       int64(usage.Used),
				Free:       int64(usage.Free),
				Percent:    usage.UsedPercent,
			}
		}
	}

	netMap := make(map[string]*NetworkMetrics)
	netStats, _ := net.IOCounters(true)
	for _, n := range netStats {
		netMap[n.Name] = &NetworkMetrics{
			Interface:  n.Name,
			BytesIn:    int64(n.BytesRecv),
			BytesOut:   int64(n.BytesSent),
			PacketsIn:  int64(n.PacketsRecv),
			PacketsOut: int64(n.PacketsSent),
			ErrorsIn:   int64(n.Errin),
			ErrorsOut:  int64(n.Errout),
			DroppedIn:  int64(n.Dropin),
			DroppedOut: int64(n.Dropout),
		}
	}
	
	im.mu.Lock()
	defer im.mu.Unlock()
	
	hostMetrics := &HostMetrics{
		Hostname:      hostname,
		CPUUsage:      totalCPU,
		MemoryTotal:   int64(vMem.Total),
		MemoryUsed:    int64(vMem.Used),
		MemoryFree:    int64(vMem.Free),
		MemoryPercent: vMem.UsedPercent,
		Disks:         diskMap,
		Interfaces:    netMap,
		Timestamp:     time.Now(),
		LastUpdated:   time.Now(),
		OS:            hostInfo.OS,
		OSVersion:     hostInfo.PlatformVersion,
		Kernel:        hostInfo.KernelVersion,
		Uptime:        time.Duration(hostInfo.Uptime) * time.Second,
	}
	
	if loadAvg != nil {
		hostMetrics.LoadAverage = [3]float64{loadAvg.Load1, loadAvg.Load5, loadAvg.Load15}
	}
	
	// TODO: Implement Process counting
	hostMetrics.ProcessCount = int(hostInfo.Procs)

	im.hosts[hostname] = hostMetrics
}

// processMonitoringWorker periodically collects process metrics
func (im *InfrastructureMonitor) processMonitoringWorker() {
	ticker := time.NewTicker(im.config.MetricsInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			im.collectProcessMetrics()
		case <-im.shutdown:
			return
		}
	}
}

// collectProcessMetrics collects process-level metrics
func (im *InfrastructureMonitor) collectProcessMetrics() {
	procs, err := process.Processes()
	if err != nil {
		im.logger.Error("Failed to list processes", "error", err)
		return
	}
	
	im.mu.Lock()
	defer im.mu.Unlock()
	
	// Clear old processes or update? For now, we rebuild the map to avoid stale processes
	im.processes = make(map[string]*ProcessMetrics)
	
	for _, p := range procs {
		name, _ := p.Name()
		username, _ := p.Username()
		cpuPercent, _ := p.CPUPercent()
		memInfo, _ := p.MemoryInfo()
		
		// Sampling: if enabled and not lucky, skip (unless it's a heavy resource user?)
		// Simplified sampling implementation
		if im.config.ProcessSampling && im.config.ProcessSamplingRate < 1.0 {
			// Naive sampling: just skip based on PID modulo? 
			// Or maybe just skip random ones? 
			// For stability, let's keep it simple: collect all for now or implement proper sampling.
			// Implementing a simple deterministic sampling based on PID
			if float64(p.Pid % 100) / 100.0 > im.config.ProcessSamplingRate {
				continue
			}
		}
		
		var memBytes int64
		if memInfo != nil {
			memBytes = int64(memInfo.RSS)
		}
		
		pm := &ProcessMetrics{
			PID:           int(p.Pid),
			Name:          name,
			User:          username,
			CPUPercent:    cpuPercent,
			MemoryBytes:   memBytes,
			Timestamp:     time.Now(),
		}
		
		// Get IO counters if possible
		ioCounters, err := p.IOCounters()
		if err == nil && ioCounters != nil {
			pm.ReadBytes = int64(ioCounters.ReadBytes)
			pm.WriteBytes = int64(ioCounters.WriteBytes)
			pm.ReadOps = int64(ioCounters.ReadCount)
			pm.WriteOps = int64(ioCounters.WriteCount)
		}
		
		im.processes[fmt.Sprintf("%d", p.Pid)] = pm
	}
}

// containerMonitoringWorker periodically collects container metrics
func (im *InfrastructureMonitor) containerMonitoringWorker() {
	ticker := time.NewTicker(im.config.MetricsInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			im.collectContainerMetrics()
		case <-im.shutdown:
			return
		}
	}
}

// collectContainerMetrics collects container-level metrics
func (im *InfrastructureMonitor) collectContainerMetrics() {
	// Get Docker stats
	stats, err := docker.GetDockerStat()
	if err != nil {
		im.logger.Error("Error collecting docker stats", "error", err)
		return
	}

	im.mu.Lock()
	defer im.mu.Unlock()
	
	for _, s := range stats {
		// Calculate memory usage (simplified as gopsutil might not give all details directly in Stat)
		// We might need CgroupCPU / CgroupMem if GetDockerStat doesn't provide enough.
		// GetDockerStat returns Cgroup stats mainly.
		
		metrics := &ContainerMetrics{
			ContainerID:   s.ContainerID,
			ContainerName: s.Name,
			Image:         s.Image,
			Status:        s.Status,
			Timestamp:     time.Now(),
			// ProcessCount:  s.Pids, // If available
		}
		
		// Attempt to get more detailed usage if available via other calls or map existing fields
		// gopsutil docker stat is limited. 
		// For now, populate what we can.
		
		im.containers[s.ContainerID] = metrics
	}
}

// discoveryWorker periodically discovers resources
func (im *InfrastructureMonitor) discoveryWorker() {
	ticker := time.NewTicker(im.config.DiscoveryInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			im.discover()
		case <-im.shutdown:
			return
		}
	}
}

// discover discovers resources
func (im *InfrastructureMonitor) discover() {
	im.mu.Lock()
	defer im.mu.Unlock()
	
	im.discovery.discoveredAt = time.Now()
	
	// Discover hosts, containers, and Kubernetes clusters
	// This is simplified - would use actual discovery mechanisms
}

// GetHostMetrics returns metrics for a host
func (im *InfrastructureMonitor) GetHostMetrics(hostname string) *HostMetrics {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.hosts[hostname]
}

// GetContainerMetrics returns metrics for a container
func (im *InfrastructureMonitor) GetContainerMetrics(containerID string) *ContainerMetrics {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.containers[containerID]
}

// ListHosts returns all monitored hosts
func (im *InfrastructureMonitor) ListHosts() []*HostMetrics {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	hosts := []*HostMetrics{}
	for _, host := range im.hosts {
		hosts = append(hosts, host)
	}
	return hosts
}

// ListContainers returns all monitored containers
func (im *InfrastructureMonitor) ListContainers() []*ContainerMetrics {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	containers := []*ContainerMetrics{}
	for _, container := range im.containers {
		containers = append(containers, container)
	}
	return containers
}

// GetResourceInventory returns a complete resource inventory
func (im *InfrastructureMonitor) GetResourceInventory() map[string]interface{} {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	return map[string]interface{}{
		"hosts":      len(im.hosts),
		"containers": len(im.containers),
		"processes":  len(im.processes),
		"kubernetes_clusters": len(im.kubernetes),
	}
}

// HealthCheck returns health status of all resources
func (im *InfrastructureMonitor) HealthCheck() map[string]string {
	im.mu.RLock()
	defer im.mu.RUnlock()
	
	health := make(map[string]string)
	
	for hostname, host := range im.hosts {
		status := "healthy"
		
		if host.MemoryPercent > 90 {
			status = "warning"
		}
		if host.MemoryPercent > 95 {
			status = "critical"
		}
		
		health[hostname] = status
	}
	
	return health
}

// Shutdown gracefully shuts down the monitor
func (im *InfrastructureMonitor) Shutdown() error {
	close(im.shutdown)
	return nil
}

// AutoscalingRecommender provides autoscaling recommendations
type AutoscalingRecommender struct {
	monitor *InfrastructureMonitor
}

// NewAutoscalingRecommender creates a new recommender
func NewAutoscalingRecommender(monitor *InfrastructureMonitor) *AutoscalingRecommender {
	return &AutoscalingRecommender{
		monitor: monitor,
	}
}

// GetRecommendations returns autoscaling recommendations
func (ar *AutoscalingRecommender) GetRecommendations() []map[string]interface{} {
	ar.monitor.mu.RLock()
	defer ar.monitor.mu.RUnlock()
	
	recommendations := []map[string]interface{}{}
	
	// Analyze current metrics and recommend scaling
	for _, container := range ar.monitor.containers {
		if container.CPUUsage > 80 {
			recommendations = append(recommendations, map[string]interface{}{
				"resource":        "container",
				"target":          container.ContainerName,
				"metric":          "cpu",
				"current":         container.CPUUsage,
				"threshold":       80,
				"recommendation":  "scale_up",
				"severity":        "high",
			})
		}
	}
	
	return recommendations
}

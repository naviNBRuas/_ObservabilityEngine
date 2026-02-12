package correlation

import "time"

// Signal represents a rich signal with context
type Signal struct {
	ID                string
	Name              string
	Type              string // "metric", "log", "trace", "event", "alert"
	Source            string
	Service           string
	Component         string
	Timestamp         time.Time
	Value             float64
	Confidence        float64
	ChangeRate        float64
	Velocity          float64
	Acceleration      float64
	Metadata          map[string]interface{}
	Tags              map[string]string
	Context           *SignalContext
	Attributes        map[string]float64
	DerivativeSignals []*Signal
	TimeToImpact      time.Duration
	ImpactRadius      int
}

// SignalContext captures execution context
type SignalContext struct {
	RequestID        string
	TraceID          string
	UserID           string
	SessionID        string
	Environment      string
	Region           string
	AZ               string
	Datacenter       string
	Host             string
	Container        string
	Kubernetes       *K8sContext
	CloudProvider    string
	Custom           map[string]interface{}
}

// K8sContext captures Kubernetes context
type K8sContext struct {
	Cluster   string
	Namespace string
	Pod       string
	Node      string
	Workload  string
	Replica   int
}

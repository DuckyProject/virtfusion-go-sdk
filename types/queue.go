package types

import "time"

// QueueInfo 队列信息
type QueueInfo struct {
	ID             int             `json:"id"`
	JobID          string          `json:"jobId"`
	Job            string          `json:"job"`
	HypervisorID   int             `json:"hypervisorId"`
	ServerID       int             `json:"serverId"`
	Action         string          `json:"action"`
	Queue          string          `json:"queue"`
	Started        time.Time       `json:"started"`
	Updated        time.Time       `json:"updated"`
	Finished       time.Time       `json:"finished"`
	Failed         bool            `json:"failed"`
	Progress       int             `json:"progress"`
	Errors         QueueErrors     `json:"errors"`
	PrimaryActions []PrimaryAction `json:"primaryActions"`
	SubActions     []any           `json:"subActions"`
}

// QueueErrors 队列错误信息
type QueueErrors struct {
	Exception ExceptionInfo `json:"exception"`
}

// ExceptionInfo 异常信息
type ExceptionInfo struct {
	Stringable bool  `json:"stringable"`
	Errors     []any `json:"errors"`
	Type       any   `json:"type"`
	Trace      any   `json:"trace"`
	Message    any   `json:"message"`
}

// PrimaryAction 主要动作信息
type PrimaryAction struct {
	Type       string     `json:"type"`
	DataType   string     `json:"dataType"`
	Data       ActionData `json:"data,omitempty"`
	Created    time.Time  `json:"created"`
	Updated    time.Time  `json:"updated"`
	SystemData SystemData `json:"systemData,omitempty"`
}

// ActionData 动作数据
type ActionData struct {
	Success    bool           `json:"success"`
	Version    string         `json:"version"`
	SetOpts    SetOptions     `json:"setOpts"`
	Actions    ActionDetails  `json:"actions"`
	StatusTree StatusTreeInfo `json:"statusTree"`
}

// SetOptions 设置选项
type SetOptions struct {
	FailOnVersionCheck     bool `json:"failOnVersionCheck"`
	FailOnDisasterRecovery bool `json:"failOnDisasterRecovery"`
	CreateDirStructure     bool `json:"createDirStructure"`
	WriteXMLConfiguration  bool `json:"writeXMLConfiguration"`
	FailOnCustomXML        bool `json:"failOnCustomXML"`
	FailOnPriorityXML      bool `json:"failOnPriorityXML"`
	FailOnElevateXML       bool `json:"failOnElevateXML"`
}

// ActionDetails 动作详情
type ActionDetails struct {
	CreateDirStructure DirStructureInfo `json:"createDirStructure"`
}

// DirStructureInfo 目录结构信息
type DirStructureInfo struct {
	Requested bool `json:"requested"`
	Output    any  `json:"output"`
	Msg       any  `json:"msg"`
	Success   bool `json:"success"`
}

// StatusTreeInfo 状态树信息
type StatusTreeInfo struct {
	DisasterRecoveryActive bool `json:"disasterRecoveryActive"`
	CustomXML              bool `json:"customXML"`
	PriorityXML            bool `json:"priorityXML"`
	ElevateXML             bool `json:"elevateXML"`
}

// SystemData 系统数据
type SystemData struct {
	System SystemInfo `json:"system"`
}

// SystemInfo 系统信息
type SystemInfo struct {
	Success     bool              `json:"success"`
	Errors      []any             `json:"errors"`
	Commandline []CommandlineInfo `json:"commandline"`
	Data        [][]FilterData    `json:"data"`
}

// CommandlineInfo 命令行信息
type CommandlineInfo struct {
	Success    bool    `json:"success"`
	ExitOnZero bool    `json:"exitOnZero"`
	Command    string  `json:"command"`
	ExitCode   int     `json:"exit_code"`
	Pid        int     `json:"pid"`
	Started    float64 `json:"started"`
	Env        EnvInfo `json:"env"`
	Timeout    int     `json:"timeout"`
	Output     string  `json:"output"`
	Error      string  `json:"error"`
}

// EnvInfo 环境信息
type EnvInfo struct {
	PATH string `json:"PATH"`
}

// FilterData 过滤器数据
type FilterData struct {
	FilterList            any        `json:"filter_list"`
	FilterApply           any        `json:"filter_apply"`
	FilterApplySuccess    bool       `json:"filter_apply_success"`
	FilterApplyError      bool       `json:"filter_apply_error"`
	FilterApplyErrorTrace bool       `json:"filter_apply_error_trace"`
	FilterApplyCli        any        `json:"filter_apply_cli"`
	FilterApplyCode       any        `json:"filter_apply_code"`
	TmpFilter1            string     `json:"tmp_filter_1"`
	TmpFilter2            string     `json:"tmp_filter_2"`
	Sha1                  string     `json:"sha1"`
	Sha1Last              string     `json:"sha1_last"`
	Native                NativeInfo `json:"native"`
}

// NativeInfo 原生信息
type NativeInfo struct {
	Primary   []any `json:"primary"`
	Secondary []any `json:"secondary"`
}

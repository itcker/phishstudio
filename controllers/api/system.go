package api

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/gophish/gophish/models"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

// memUsage 是内存/磁盘占用的统一结构。
type usageStat struct {
	Total   uint64  `json:"total"`
	Used    uint64  `json:"used"`
	Percent float64 `json:"percent"`
}

// procStat 是 gophish 进程自身的运行状态。
type procStat struct {
	Goroutines int   `json:"goroutines"`
	HeapMB     int   `json:"heap_mb"`
	UptimeSec  int64 `json:"uptime_sec"`
}

// SystemStats 返回服务器 CPU / 内存 / 磁盘占用与进程状态，供仪表盘轮询。
// 挂在管理端 API 鉴权之后，不对钓鱼页面服务暴露。
func (as *Server) SystemStats(w http.ResponseWriter, r *http.Request) {
	resp := map[string]interface{}{}

	// CPU：interval=0 基于上次采样计算，首次调用返回自开机以来的平均值
	percent, err := cpu.Percent(0, false)
	if err == nil && len(percent) > 0 {
		resp["cpu_percent"] = round1(percent[0])
	} else {
		resp["cpu_percent"] = 0
	}

	// 内存
	if vm, err := mem.VirtualMemory(); err == nil {
		resp["mem"] = usageStat{
			Total:   vm.Total,
			Used:    vm.Used,
			Percent: round1(vm.UsedPercent),
		}
	}

	// 磁盘：取工作目录所在卷（单目录部署即数据所在盘）
	if du, err := disk.Usage("."); err == nil {
		resp["disk"] = usageStat{
			Total:   du.Total,
			Used:    du.Used,
			Percent: round1(du.UsedPercent),
		}
	}

	// 进程自身
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	uptime := int64(0)
	if p, err := process.NewProcess(int32(os.Getpid())); err == nil {
		if created, err := p.CreateTime(); err == nil {
			uptime = time.Now().UnixMilli() - int64(created)
		}
	}
	resp["proc"] = procStat{
		Goroutines: runtime.NumGoroutine(),
		HeapMB:     int(ms.Alloc / 1024 / 1024),
		UptimeSec:  uptime / 1000,
	}

	resp["server_time"] = time.Now().Format(time.RFC3339)
	JSONResponse(w, models.Response{Success: true, Data: resp}, http.StatusOK)
}

// round1 保留一位小数。
func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

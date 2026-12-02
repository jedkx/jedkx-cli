//go:build windows

package launch

import (
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
)

const stillActive = 259 // STILL_ACTIVE

func alive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if windows.GetExitCodeProcess(h, &code) != nil {
		return false
	}
	return code == stillActive
}

// started is when process pid was created (0 if it does not run). With the pid it
// names one process: Windows hands a freed pid to the next process soon.
func started(pid int) int64 {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	var c, e, k, u windows.Filetime
	if windows.GetProcessTimes(h, &c, &e, &k, &u) != nil {
		return 0
	}
	var code uint32
	if windows.GetExitCodeProcess(h, &code) != nil || code != stillActive {
		return 0
	}
	return c.Nanoseconds()
}

// stopTree ends the tool and anything it started (node, shells, MCP servers).
func stopTree(p *os.Process) {
	if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run(); err != nil {
		_ = p.Kill()
	}
}

// focusWT selects a unique Windows Terminal tab. Claude decorates its title
// with symbols such as ✳, ◐ and ◑ as it moves between idle and working.
func focusWT(titles []string) bool {
	if len(titles) == 0 {
		return false
	}
	const script = `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$A=[System.Windows.Automation.AutomationElement]; $P=[System.Windows.Automation.PropertyCondition]
$tabs=New-Object $P($A::ControlTypeProperty,[System.Windows.Automation.ControlType]::TabItem)
$windows=New-Object $P($A::ClassNameProperty,'CASCADIA_HOSTING_WINDOW_CLASS')
$titles=@((ConvertFrom-Json -InputObject $env:JEDKX_TAB) | Where-Object { $_ })
$candidates=@()
foreach($w in $A::RootElement.FindAll('Children',$windows)){
  foreach($tab in $w.FindAll('Descendants',$tabs)){
    $name=$tab.Current.Name
    if($titles -ccontains $name -or $titles -ccontains ($name -creplace '^[✳◐◑◒◓] +','')){
      $candidates+=@{Tab=$tab; Window=$w}
    }
  }
}
if($candidates.Count -ne 1){ exit 1 }
$match=$candidates[0]
$match.Tab.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern).Select()
try { $match.Window.SetFocus() } catch {}
exit 0`

	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	data, _ := json.Marshal(titles)
	c.Env = append(os.Environ(), "JEDKX_TAB="+string(data))
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Run() == nil
}

//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const autostartValueName = "定时闹钟GO"

// isAutoStart 检查开机启动是否已设置（HKCU Run 注册表）
func isAutoStart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(autostartValueName)
	return err == nil
}

// setAutoStart 设置或取消开机启动
func setAutoStart(enable bool) error {
	if enable {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		return k.SetStringValue(autostartValueName, `"`+exe+`"`)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err // 键不存在等于已取消
	}
	defer k.Close()
	if err := k.DeleteValue(autostartValueName); err != nil {
		return nil // 值本来就不存在，视为成功
	}
	return nil
}

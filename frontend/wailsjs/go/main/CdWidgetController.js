// 手动维护的绑定（wails 生成器不含此 controller，重新生成会被清掉）
export function Info() {
  return window['go']['main']['CdWidgetController']['Info']();
}

export function Close() {
  return window['go']['main']['CdWidgetController']['Close']();
}

export function CancelItem(arg1) {
  return window['go']['main']['CdWidgetController']['CancelItem'](arg1);
}

export function More(arg1, arg2) {
  return window['go']['main']['CdWidgetController']['More'](arg1, arg2);
}

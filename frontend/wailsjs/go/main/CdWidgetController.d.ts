// 手动维护的绑定（wails 生成器不含此 controller，重新生成会被清掉）
export function Info(): Promise<any>;

export function Close(): Promise<void>;

export function CancelItem(arg1: string): Promise<void>;

export function More(arg1: number, arg2: string): Promise<void>;

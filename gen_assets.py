# -*- coding: utf-8 -*-
"""生成定时闹钟GO的资源文件：默认提示音 WAV、应用图标 PNG/ICO（超采样 iOS 风格）"""
import math
import struct
import wave
import zlib
import os
from array import array

ROOT = os.path.dirname(os.path.abspath(__file__))
os.makedirs(os.path.join(ROOT, 'build', 'windows'), exist_ok=True)
os.makedirs(os.path.join(ROOT, 'assets'), exist_ok=True)

# ---------------- 1. 默认提示音：柔和的三音上行钟声 ----------------
SR = 44100
notes = [783.99, 987.77, 1318.51]  # G5 B5 E6，柔和上行
seg_len = 0.9
samples = []
for i, freq in enumerate(notes):
    start = int(SR * seg_len * i)
    dur = int(SR * seg_len)
    for t in range(dur):
        tt = t / SR
        env = math.exp(-3.5 * tt)
        v = (math.sin(2*math.pi*freq*tt) * 0.6
             + math.sin(2*math.pi*freq*2*tt) * 0.22
             + math.sin(2*math.pi*freq*3.01*tt) * 0.10)
        idx = start + t
        while idx >= len(samples):
            samples.append(0.0)
        samples[idx] += v * env * 0.32
tail = int(SR * 0.5)
while len(samples) < int(SR*seg_len*len(notes)) + tail:
    samples.append(0.0)
peak = max(abs(s) for s in samples) or 1.0
frames = b''.join(struct.pack('<h', int(max(-1, min(1, s/peak*0.85)) * 32767)) for s in samples)
with wave.open(os.path.join(ROOT, 'assets', 'default_alarm.wav'), 'wb') as w:
    w.setnchannels(1)
    w.setsampwidth(2)
    w.setframerate(SR)
    w.writeframes(frames)
print('default_alarm.wav OK, %.1fs' % (len(samples)/SR))

# ---------------- 2. 图标：超采样渲染 iOS 风格时钟 ----------------
# 设计：深空灰渐变 squircle + 白色表盘 + 精细刻度 + 时/分针 + 红秒针
def squircle_sdf(nx, ny):
    """iOS 连续曲率圆角（superellipse n=5），nx/ny ∈ [-1,1]，返回 <0 在内部"""
    n = 5.0
    return abs(nx)**n + abs(ny)**n - 1.0

def clamp01(v):
    return 0.0 if v < 0 else (1.0 if v > 1 else v)

def mix(c1, c2, t):
    return tuple(c1[i] + (c2[i]-c1[i])*t for i in range(3))

def pixel_color(nx, ny):
    """nx, ny ∈ [-1,1]，返回 (r,g,b,a) 0~1 浮点"""
    d = squircle_sdf(nx, ny)
    # 抗锯齿边缘宽度
    edge = 0.008
    alpha = clamp01(0.5 - d/edge)
    if alpha <= 0:
        return (0, 0, 0, 0)
    # 背景：深空灰对角渐变
    t = clamp01((nx + ny + 2) / 4)
    bg = mix((0x3a, 0x3c, 0x40), (0x16, 0x17, 0x19), t)
    # 表盘：略偏上的白圆，带立体感
    cx, cy = 0.0, 0.02
    face_r = 0.72
    dist = math.hypot(nx-cx, ny-cy)
    if dist <= face_r:
        fr = clamp01(face_r - dist)
        face = mix((0xff, 0xff, 0xff), (0xea, 0xeb, 0xef), clamp01(dist/face_r))
        a = clamp01(fr/0.012)  # 表盘边缘抗锯齿
        col = mix(bg, face, a)
    else:
        col = bg
        # 表盘外圈金属环
        if abs(dist - face_r) < 0.035:
            ring = mix((0xc8, 0xcc, 0xd4), (0x8e, 0x93, 0x9c), t)
            aa = clamp01(1 - abs(dist - face_r)/0.035)
            col = mix(bg, ring, aa*0.9*alpha)
    if dist <= face_r:
        # 刻度：12 主刻度（粗）+ 60 次刻度（细）
        ang = math.atan2(nx-cx, ny-cy)  # 从 12 点方向顺时针
        deg = math.degrees(ang) % 360
        minute_idx = round(deg / 6) % 60
        tick_r1, tick_r2 = face_r*0.86, face_r*0.93
        if minute_idx % 5 == 0:
            if tick_r1*0.99 <= dist <= tick_r2 and abs(deg - minute_idx*6) < 2.4:
                col = mix(col, (0x2c, 0x2c, 0x2e), 0.85)
        else:
            if face_r*0.895 <= dist <= tick_r2 and abs(deg - minute_idx*6) < 1.0:
                col = mix(col, (0x9a, 0x9e, 0xa6), 0.8)
        # 时针（10:09:30 经典表位）
        def hand(px, py, angle_deg, length, width, color):
            """点到从中心出发的线段的距离着色"""
            rad = math.radians(angle_deg)
            hx, hy = cx + math.sin(rad)*length, cy - math.cos(rad)*length
            # 点到线段 (cx,cy)-(hx,hy) 距离
            dx, dy = hx-px, hy-py
            L2 = dx*dx + dy*dy
            tt = 0 if L2 == 0 else max(0, min(1, ((px-cx)*dx + (py-cy)*dy)/L2))
            dseg = math.hypot(px - (cx+tt*dx), py - (cy+tt*dy))
            return clamp01(1 - dseg/width)
        hour_a = (10 + 9/60) * 30.0     # 304.5°
        min_a  = 9 * 6.0                # 54°
        sec_a  = 30 * 6.0               # 180°
        hh = hand(nx, ny, hour_a, face_r*0.52, face_r*0.055, None)
        if hh:
            col = mix(col, (0x1d, 0x1d, 0x1f), hh)
        mh = hand(nx, ny, min_a, face_r*0.74, face_r*0.04, None)
        if mh:
            col = mix(col, (0x1d, 0x1d, 0x1f), mh)
        sh = hand(nx, ny, sec_a, face_r*0.80, face_r*0.016, None)
        if sh:
            col = mix(col, (0xff, 0x3b, 0x30), sh)
        # 中心圆点
        cd = math.hypot(nx-cx, ny-cy)
        if cd < face_r*0.055:
            col = mix(col, (0xff, 0x3b, 0x30), clamp01((face_r*0.055 - cd)/0.01))
    return (col[0], col[1], col[2], alpha)

def render_icon(size_out, ss=3):
    """size_out 输出尺寸，ss 超采样倍数"""
    hi = size_out * ss
    acc = array('d', [0.0]) * (size_out * size_out * 4)
    acc = array('d', [0.0] * (size_out * size_out * 4))
    inv = 1.0 / (ss*ss)
    for y in range(hi):
        ny = (y + 0.5) / hi * 2 - 1
        bucket_y = y // ss
        for x in range(hi):
            nx = (x + 0.5) / hi * 2 - 1
            r, g, b, a = pixel_color(nx, ny)
            bi = (bucket_y * size_out + x // ss) * 4
            acc[bi] += r / 255.0; acc[bi+1] += g / 255.0; acc[bi+2] += b / 255.0; acc[bi+3] += a
    rows = []
    for y in range(size_out):
        row = b'\x00'
        for x in range(size_out):
            bi = (y * size_out + x) * 4
            row += bytes((
                int(clamp01(acc[bi]*inv) * 255 + 0.5),
                int(clamp01(acc[bi+1]*inv) * 255 + 0.5),
                int(clamp01(acc[bi+2]*inv) * 255 + 0.5),
                int(clamp01(acc[bi+3]*inv) * 255 + 0.5),
            ))
        rows.append(row)
    return b''.join(rows)

def write_png(path, w, h, raw):
    def chunk(tag, data):
        c = struct.pack('>I', len(data)) + tag + data
        return c + struct.pack('>I', zlib.crc32(tag + data) & 0xffffffff)
    png = (b'\x89PNG\r\n\x1a\n'
           + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0))
           + chunk(b'IDAT', zlib.compress(raw, 9))
           + chunk(b'IEND', b''))
    with open(path, 'wb') as f:
        f.write(png)
    print(os.path.basename(path), 'OK', len(png), 'bytes')

icon512_raw = render_icon(512, ss=3)
write_png(os.path.join(ROOT, 'build', 'appicon.png'), 512, 512, icon512_raw)
tray_raw = render_icon(64, ss=3)
write_png(os.path.join(ROOT, 'assets', 'tray.png'), 64, 64, tray_raw)

# ---------------- 3. 多尺寸 ICO（16/24/32/48/64/128/256 各自清晰） ----------------
def raw_rows(raw, w):
    """把 render_icon 的 PNG 扫描线数据（每行 1 字节过滤头）拆成纯像素行列表"""
    stride = 1 + w*4
    return [raw[y*stride+1 : (y+1)*stride] for y in range(w)]

def downsample2x(raw, w):
    """2x2 盒式降采样（正确按含过滤头的行距解析）"""
    src_rows = raw_rows(raw, w)
    h = w // 2
    rows = []
    for y in range(h):
        r0, r1 = src_rows[y*2], src_rows[y*2+1]
        row = b'\x00'
        for x in range(h):
            for k in range(4):
                a = r0[x*8+k] + r0[x*8+4+k] + r1[x*8+k] + r1[x*8+4+k]
                row += bytes((a // 4,))
        rows.append(row)
    return b''.join(rows)

def make_dib(raw, w):
    """RGBA 像素数据 → ICO 的 32bpp DIB 条目（BITMAPINFOHEADER + 自底向上 BGRA + AND 掩码）"""
    header = struct.pack('<IiiHHIIiiII', 40, w, w*2, 1, 32, 0, w*w*4, 0, 0, 0, 0)
    rows = raw_rows(raw, w)
    xor = b''
    for y in range(w-1, -1, -1):  # 自底向上
        px = rows[y]
        row = b''
        for x in range(w):
            r, g, b, a = px[x*4], px[x*4+1], px[x*4+2], px[x*4+3]
            row += bytes((b, g, r, a))
        xor += row
    mask_row = b'\x00' * (((w + 31) // 32) * 4)  # 全零掩码（透明度走 alpha 通道）
    and_mask = mask_row * w
    return header + xor + and_mask

def make_png(w, h, raw):
    """raw 扫描线数据 → 完整 PNG 字节流"""
    def chunk(tag, data):
        c = struct.pack('>I', len(data)) + tag + data
        return c + struct.pack('>I', zlib.crc32(tag + data) & 0xffffffff)
    return (b'\x89PNG\r\n\x1a\n'
            + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0))
            + chunk(b'IDAT', zlib.compress(raw, 9))
            + chunk(b'IEND', b''))

# 大尺寸用降采样链，24/48 直接高倍率渲染保证清晰
chain = [(512, icon512_raw)]
cur = 512
for target in (256, 128, 64, 32, 16):
    chain.append((target, downsample2x(chain[-1][1], cur)))
    cur = target
images = dict(chain)
for size in (24, 48):
    images[size] = render_icon(size, ss=6)

order = [16, 24, 32, 48, 64, 128, 256]
ico = struct.pack('<HHH', 0, 1, len(order))
offset = 6 + 16 * len(order)
for size in order:
    wbyte = 0 if size >= 256 else size
    if size >= 256:
        data = make_png(size, size, images[size])   # 256px 条目用 PNG 压缩
    else:
        data = make_dib(images[size], size)         # 小尺寸必须是无压缩 DIB
    ico += struct.pack('<BBBBHHII', wbyte, wbyte, 0, 0, 1, 32, len(data), offset)
    offset += len(data)
for size in order:
    if size >= 256:
        data = make_png(size, size, images[size])
    else:
        data = make_dib(images[size], size)
    ico += data
with open(os.path.join(ROOT, 'build', 'windows', 'icon.ico'), 'wb') as f:
    f.write(ico)
print('icon.ico OK (multi-size DIB+PNG: %s)' % ', '.join(str(s) for s in order))

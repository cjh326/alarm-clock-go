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

# ---------------- 1b. 内置音色库：钢琴 / 流水 / 小鸟（纯合成，随 exe 内嵌） ----------------
import random

def write_wav_file(path, buf, gain=0.85):
    peak = max(abs(s) for s in buf) or 1.0
    frames = b''.join(struct.pack('<h', int(max(-1, min(1, s/peak*gain)) * 32767)) for s in buf)
    with wave.open(path, 'wb') as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(SR)
        w.writeframes(frames)

def loop_crossfade(buf, fade=0.35):
    """尾部 fade 秒与开头交叉混合后截掉尾部，让 beep.Loop 无缝循环"""
    n = len(buf)
    f = int(SR * fade)
    if f >= n // 2:
        f = n // 4
    out = list(buf[:n - f])
    for i in range(f):
        w = i / f
        out[i] = buf[i] * w + buf[n - f + i] * (1 - w)
    return out

def synth_piano():
    """钢琴琶音 C5-E5-G5-C6 + 低音垫，泛音列随阶数加速衰减"""
    dur = 4.2
    n = int(SR * dur)
    buf = [0.0] * n
    def add_note(freq, start, amp, decay):
        s0 = int(SR * start)
        ln = min(int(SR * 3.2), n - s0)
        for t in range(ln):
            tt = t / SR
            atk = min(1.0, tt / 0.008)  # 8ms 快起音
            env = math.exp(-decay * tt) * atk
            v = (math.sin(2*math.pi*freq*tt)
                 + 0.55 * math.sin(2*math.pi*freq*2*tt) * math.exp(-3.5*tt)
                 + 0.28 * math.sin(2*math.pi*freq*3.01*tt) * math.exp(-5*tt)
                 + 0.10 * math.sin(2*math.pi*freq*4.02*tt) * math.exp(-7*tt))
            buf[s0 + t] += v * env * amp
    for f, s in [(523.25, 0.0), (659.25, 0.35), (783.99, 0.7), (1046.50, 1.05)]:
        add_note(f, s, 0.30, 2.4)
    for f in (130.81, 196.00):  # C3 G3 轻垫底
        add_note(f, 0.0, 0.10, 1.6)
    return loop_crossfade(buf)

def synth_water():
    """低通白噪声做溪流底 + 随机短促气泡滑音，稳态噪声天然适合循环"""
    dur = 4.5
    n = int(SR * dur)
    rnd = random.Random(42)
    buf = [0.0] * n
    lp = 0.0
    for i in range(n):
        t = i / SR
        a = 0.10
        lp += a * (rnd.uniform(-1, 1) - lp)
        mod = 0.75 + 0.18 * math.sin(2*math.pi*0.35*t + 1.0) + 0.10 * math.sin(2*math.pi*0.9*t + 2.5)
        buf[i] = lp * mod
    for _ in range(36):
        s0 = rnd.randint(0, n - int(SR*0.06) - 1)
        f0 = rnd.uniform(300, 1000)
        f1 = f0 * rnd.uniform(1.3, 2.2)
        ln = int(SR * rnd.uniform(0.02, 0.05))
        amp = rnd.uniform(0.15, 0.4) * 0.25
        ph = 0.0
        for j in range(ln):
            fr = f0 + (f1 - f0) * (j / ln)
            ph += 2 * math.pi * fr / SR
            buf[s0 + j] += math.sin(ph) * math.sin(math.pi * j / ln) * amp
    return loop_crossfade(buf)

def synth_bird():
    """扫频啁啾序列：短促上滑+回落，轻二次谐波，模拟枝头小鸟"""
    dur = 3.8
    n = int(SR * dur)
    rnd = random.Random(7)
    buf = [0.0] * n
    def chirp(start, ln, f0, f1, amp):
        s0 = int(SR * start)
        ln = min(ln, n - s0)
        ph = 0.0
        for j in range(ln):
            fr = f0 + (f1 - f0) * (j / ln)
            ph += 2 * math.pi * fr / SR
            tt = j / SR
            env = math.sin(math.pi * j / ln) * min(1.0, tt / 0.005)
            v = math.sin(ph) + 0.15 * math.sin(2 * ph)
            buf[s0 + j] += v * env * amp
    pos = 0.15
    # 模式：两短啾、一记颤音、长啾收尾，循环自然衔接
    while pos < dur - 1.0:
        rep = rnd.choice([2, 2, 3])
        for k in range(rep):
            ln = int(SR * rnd.uniform(0.07, 0.11))
            chirp(pos, ln, rnd.uniform(2100, 2500), rnd.uniform(3400, 3900), 0.55)
            pos += 0.13
        # 一记快速颤音（f0↔f1 往返）
        ln = int(SR * 0.18)
        chirp(pos, ln, 3200, 2400, 0.45)
        chirp(pos + 0.09, int(SR*0.09), 2400, 3600, 0.4)
        pos += 0.3 + rnd.uniform(0.35, 0.6)
    return loop_crossfade(buf)

write_wav_file(os.path.join(ROOT, 'assets', 'piano.wav'), synth_piano())
print('piano.wav OK')
write_wav_file(os.path.join(ROOT, 'assets', 'water.wav'), synth_water())
print('water.wav OK')
write_wav_file(os.path.join(ROOT, 'assets', 'bird.wav'), synth_bird())
print('bird.wav OK')

# ---------------- 2. 图标：加载用户提供的 icon_source.png，缩放产出全套尺寸 ----------------
def read_png_rgba(path):
    """解析 8-bit RGBA PNG，返回 (w, h, rows)，rows 为每行 RGBA 像素字节"""
    data = open(path, 'rb').read()
    assert data[:8] == b'\x89PNG\r\n\x1a\n', '不是 PNG 文件'
    i, idat = 8, b''
    w = h = None
    while i < len(data):
        ln = struct.unpack('>I', data[i:i+4])[0]
        tag = data[i+4:i+8]
        if tag == b'IHDR':
            w, h, depth, ctype, _, _, interlace = struct.unpack('>IIBBBBB', data[i+8:i+21])
        elif tag == b'IDAT':
            idat += data[i+8:i+8+ln]
        elif tag == b'IEND':
            break
        i += 12 + ln
    assert depth == 8 and ctype == 6 and interlace == 0, \
        f'不支持的 PNG 格式: depth={depth} ctype={ctype} interlace={interlace}'
    raw = zlib.decompress(idat)
    stride = w * 4
    rows, prev, pos = [], bytearray(stride), 0
    for _ in range(h):
        ft = raw[pos]; pos += 1
        line = bytearray(raw[pos:pos+stride]); pos += stride
        if ft == 1:      # Sub
            for x in range(4, stride): line[x] = (line[x] + line[x-4]) & 255
        elif ft == 2:    # Up
            for x in range(stride): line[x] = (line[x] + prev[x]) & 255
        elif ft == 3:    # Average
            for x in range(stride):
                a = line[x-4] if x >= 4 else 0
                line[x] = (line[x] + ((a + prev[x]) >> 1)) & 255
        elif ft == 4:    # Paeth
            for x in range(stride):
                a = line[x-4] if x >= 4 else 0
                b = prev[x]
                c = prev[x-4] if x >= 4 else 0
                p = a + b - c
                pa, pb, pc = abs(p-a), abs(p-b), abs(p-c)
                pr = a if (pa <= pb and pa <= pc) else (b if pb <= pc else c)
                line[x] = (line[x] + pr) & 255
        rows.append(bytes(line))
        prev = line
    return w, h, rows

def resize_bilinear(rows, sw, sh, dw, dh):
    """放大用双线性插值"""
    out = []
    for dy in range(dh):
        fy = (dy + 0.5) * sh / dh - 0.5
        y0 = max(0, min(sh - 1, int(math.floor(fy))))
        y1 = min(sh - 1, y0 + 1)
        wy = max(0.0, min(1.0, fy - y0))
        r0, r1 = rows[y0], rows[y1]
        line = bytearray()
        for dx in range(dw):
            fx = (dx + 0.5) * sw / dw - 0.5
            x0 = max(0, min(sw - 1, int(math.floor(fx))))
            x1 = min(sw - 1, x0 + 1)
            wx = max(0.0, min(1.0, fx - x0))
            for k in range(4):
                v = (r0[x0*4+k] * (1-wx) * (1-wy) + r1[x0*4+k] * wx * (1-wy)
                     + r0[x1*4+k] * (1-wx) * wy + r1[x1*4+k] * wx * wy)
                line.append(int(v + 0.5))
        out.append(bytes(line))
    return out

def resize_box(rows, sw, sh, dw, dh):
    """缩小用区域平均（盒式滤波，缩到 16px 也不糊）"""
    out = []
    sx, sy = sw / dw, sh / dh
    for dy in range(dh):
        fy0, fy1 = dy * sy, (dy + 1) * sy
        y0, y1 = int(fy0), min(sh, max(int(fy0) + 1, int(math.ceil(fy1))))
        acc = [0.0] * (dw * 4)  # 浮点累加，避免溢出
        for sy_ in range(y0, y1):
            wy = min(sy_ + 1, fy1) - max(sy_, fy0)
            if wy <= 0:
                continue
            src = rows[sy_]
            for dx in range(dw):
                fx0, fx1 = dx * sx, (dx + 1) * sx
                x0, x1 = int(fx0), min(sw, max(int(fx0) + 1, int(math.ceil(fx1))))
                for sx_ in range(x0, x1):
                    wgt = wy * (min(sx_ + 1, fx1) - max(sx_, fx0))
                    if wgt <= 0:
                        continue
                    base = dx * 4
                    sb = sx_ * 4
                    for k in range(4):
                        acc[base+k] += src[sb+k] * wgt
        # 归一化：按每个像素的实际面积占比
        norm = sx * sy
        line = bytearray(dw * 4)
        for x in range(dw * 4):
            line[x] = min(255, int(acc[x] / norm + 0.5))
        out.append(bytes(line))
    return out

def raw_scanlines(rows):
    """RGBA 行列表 → 带过滤头的扫描线流（write_png/make_dib 的输入格式）"""
    return b''.join(b'\x00' + r for r in rows)

SRC = os.path.join(ROOT, 'assets', 'icon_source.png')
src_w, src_h, src_rows = read_png_rgba(SRC)
print('icon_source.png', src_w, 'x', src_h)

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

def icon_raw(size):
    """生成 size x size 的图标扫描线数据（放大双线性，缩小区域平均）"""
    if size > src_w:
        rows = resize_bilinear(src_rows, src_w, src_h, size, size)
    else:
        rows = resize_box(src_rows, src_w, src_h, size, size)
    return raw_scanlines(rows)

icon512_raw = icon_raw(512)
write_png(os.path.join(ROOT, 'build', 'appicon.png'), 512, 512, icon512_raw)
write_png(os.path.join(ROOT, 'assets', 'tray.png'), 64, 64, icon_raw(64))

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

# 大尺寸用降采样链，24/48 单独高倍率渲染
chain = [(512, icon512_raw)]
cur = 512
for target in (256, 128, 64, 32, 16):
    chain.append((target, downsample2x(chain[-1][1], cur)))
    cur = target
images = dict(chain)
for size in (24, 48):
    images[size] = icon_raw(size)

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

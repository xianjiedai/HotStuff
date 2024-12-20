import matplotlib.pyplot as plt

data = [
    ("500ms", "1.528340426s", "28.340426ms", 26),
    ("200ms", "627.199348ms", "27.199348ms", 68),
    ("100ms", "326.99219ms",  "26.99219ms", 134),
    ("50ms",  "169.016965ms", "19.016965ms", 263),
    ("20ms",  "73.090852ms",  "13.090852ms", 612),
    ("10ms",  "96.352656ms",  "66.352656ms", 374),
    ("0s",    "6.040371041s", "6.040371041s", 4),
]

def parse_time_str(timestr):
    if timestr.endswith("ms"):
        return float(timestr.replace("ms", ""))
    elif timestr.endswith("s"):
        s = float(timestr.replace("s", ""))
        return s * 1000
    else:
        if 's' in timestr:
            s = float(timestr.replace("s", ""))
            return s * 1000
        else:
            return 0.0

delays_str = []
latency_ms = []
clearedLatency_ms = []
commits_val = []

for d_str, l_str, cl_str, c in data:
    l_val = parse_time_str(l_str)
    cl_val = parse_time_str(cl_str)
    delays_str.append(d_str)
    latency_ms.append(l_val)
    clearedLatency_ms.append(cl_val)
    commits_val.append(c)

x_positions = range(len(delays_str))

fig, ax1 = plt.subplots(figsize=(10,5))
ax2 = ax1.twinx()

l1, = ax1.plot(x_positions, latency_ms, marker='o', color='r', label='Latency (ms)')
l2, = ax1.plot(x_positions, clearedLatency_ms, marker='o', color='g', label='Cleared Latency (ms)')
l3, = ax2.plot(x_positions, commits_val, marker='o', color='b', label='Commits')

ax1.set_xticks(x_positions)
ax1.set_xticklabels(delays_str)

ax1.set_xlabel('Delay')
ax1.set_ylabel('Latency (ms)', color='r')
ax2.set_ylabel('Commits', color='b')
ax1.tick_params(axis='y', labelcolor='r')
ax2.tick_params(axis='y', labelcolor='b')

lines = [l1, l2, l3]
labels = [line.get_label() for line in lines]
ax1.legend(lines, labels, loc='best')

plt.title('Throughput VS Latency')
plt.tight_layout()
plt.show()

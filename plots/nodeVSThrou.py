import matplotlib.pyplot as plt

nodes = [2, 3, 4, 8, 12, 16, 20, 24]
latency = [71.512472, 73.380473, 72.947996, 282.6994, 413.853619, 475.118725, 1414.75952, 1220.920917]  # ms
commits = [626, 610, 614, 157, 28, 5, 2, 1]

fig, ax1 = plt.subplots()

color = 'tab:red'
ax1.set_xlabel('Nodes')
ax1.set_ylabel('Latency (ms)', color=color)
ax1.plot(nodes, latency, color=color, marker='o', label='Latency')
ax1.tick_params(axis='y', labelcolor=color)

ax1.set_xticks(nodes)
ax1.set_xticklabels(nodes)

ax2 = ax1.twinx()
color = 'tab:blue'
ax2.set_ylabel('Commits', color=color)
ax2.plot(nodes, commits, color=color, marker='o', label='Commits')
ax2.tick_params(axis='y', labelcolor=color)

plt.title('Throughput VS Number of Nodes')
plt.tight_layout()

plt.show()

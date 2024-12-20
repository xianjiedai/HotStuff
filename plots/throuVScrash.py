import matplotlib.pyplot as plt


data_before = [6,9,9,10,9,9,10,9,9,9,10,9,9,9,9,9,9,9,9,9,10,9,9,9,9,9,9,9,9,9]
data_after = [1,2,2,1,1,2,2,1,1,2,2,1,1,2,2,0,2,2,2,0,2,2,0,2,2,1,1,2,2,1]

data = data_before + data_after

# x轴为1到60秒
x = range(1, 61)

fig, ax = plt.subplots(figsize=(10,5))

ax.plot(x, data, marker='o', label='Commits per second', color='b')

ax.axvline(x=30, color='r', linestyle='--', label='Node stopped at 30s')

ax.set_title('Commits Per Second Over Time')
ax.set_xlabel('Time (seconds)')
ax.set_ylabel('Commits per second')

ax.legend()
plt.tight_layout()
plt.show()

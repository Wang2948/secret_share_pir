import json
import numpy as np
import sys

with open('output_paths.json', 'r', encoding='utf-8') as f:
    data = json.load(f)

nodes = data['nodes']  # [123456789, 234567890, ...]
paths = data['paths']
# 建立 id → 连续序号 的映射（0-based）
node_to_index = {node_id: i for i, node_id in enumerate(nodes)}

# 反向：序号 → 原始 id
index_to_node = nodes  # 直接用列表即可

# 示例使用
print(len(node_to_index))
print(node_to_index[63298507])         # 輸出：0
print(index_to_node[2])                 # 輸出：63305187

n = len(paths)  # 节点数量，例如 1488

max_length = 0
max_path = None
start_idx = -1
end_idx = -1
int16_arr = np.full((len(paths), len(paths), 161), -1, dtype=np.int16)
for i in range(n):
    for j in range(n):
        path = paths[i][j]
        if path is not None:
            current_len = len(path)
            for z in range(len(path)):
                num = paths[i][j][z]
                node_id = node_to_index[num]
                idnumint16 = np.int16(node_id)
                int16_arr[i][j][z] = idnumint16
            if current_len > max_length:
                max_length = current_len
                max_path = path
                start_idx = i
                end_idx = j

print(f"最长路径长度（包含起点和终点）：{max_length} 个节点")
print(f"从 nodes[{start_idx}] 到 nodes[{end_idx}]")
print(f"路径示例：{max_path}")
print(f"int16数组内【0】【1】数据{int16_arr[0][1]}")
print("当前 Python 运行环境的字节序：", sys.byteorder)  # little 或 big
int16_arr.tofile("mapdata.bin")
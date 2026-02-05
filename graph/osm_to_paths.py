import argparse
import json
import osmium
import networkx as nx
from shapely.geometry import LineString, Point
from shapely import wkb, wkt
import math

# Haversine 公式计算两点球面距离（米）
def haversine(coord1, coord2):
    lon1, lat1 = math.radians(coord1[0]), math.radians(coord1[1])
    lon2, lat2 = math.radians(coord2[0]), math.radians(coord2[1])
    dlon = lon2 - lon1
    dlat = lat2 - lat1
    a = math.sin(dlat / 2)**2 + math.cos(lat1) * math.cos(lat2) * math.sin(dlon / 2)**2
    c = 2 * math.atan2(math.sqrt(a), math.sqrt(1 - a))
    radius = 6371000  # 地球平均半径（米）
    return radius * c

class OSMHandler(osmium.SimpleHandler):
    def __init__(self):
        super().__init__()
        self.nodes = {}  # id -> (lon, lat)
        self.ways = []   # 适合驾车的 way（列表，用于构建图）

    def node(self, n):
        self.nodes[n.id] = (n.location.lon, n.location.lat)

    def way(self, w):
        tags = w.tags
        # 过滤适合驾车的道路（可根据需求调整，如 'walk' 或 'bike'）
        highway = tags.get('highway')
        if highway in ['motorway', 'trunk', 'primary', 'secondary', 'tertiary',
                       'unclassified', 'residential', 'service', 'motorway_link',
                       'trunk_link', 'primary_link', 'secondary_link', 'tertiary_link']:
            # 排除禁止机动车
            if tags.get('motor_vehicle') == 'no' or tags.get('access') == 'private':
                return
            # 处理 oneway
            oneway = tags.get('oneway')
            if oneway == 'yes' or oneway == '1' or oneway == '-1':
                reverse = (oneway == '-1')
            else:
                reverse = False  # 非单向，可双向

            node_ids = [nd.ref for nd in w.nodes]
            if len(node_ids) < 2:
                return

            if reverse:
                node_ids = list(reversed(node_ids))

            self.ways.append((node_ids, reverse))  # reverse 表示是否需要反向添加边

def build_graph(handler):
    G = nx.DiGraph()  # 有向图，支持单向路
    for node_ids, is_reverse in handler.ways:
        for i in range(len(node_ids) - 1):
            u = node_ids[i]
            v = node_ids[i + 1]
            if u not in handler.nodes or v not in handler.nodes:
                continue
            coord_u = handler.nodes[u]
            coord_v = handler.nodes[v]
            length = haversine(coord_u, coord_v)
            G.add_edge(u, v, length=length, nodes=[u, v])

            # 如果不是单向，添加反向边
            if not is_reverse:
                G.add_edge(v, u, length=length, nodes=[v, u])

    return G

def main():
    parser = argparse.ArgumentParser(description="从 OSM 文件生成每对节点间导航路径的 JSON（三维列表：paths[i][j] = 节点ID列表）")
    parser.add_argument('input_osm', help='输入的 .osm 文件路径')
    parser.add_argument('output_json', help='输出的 JSON 文件路径')
    parser.add_argument('--sample', type=int, default=0, help='如果节点太多，为加速测试，只取前 N 个节点计算 all pairs（0 表示全部，慎用！）')
    args = parser.parse_args()

    # 解析 OSM
    handler = OSMHandler()
    handler.apply_file(args.input_osm)

    print(f"解析完成：{len(handler.nodes)} 个节点，{len(handler.ways)} 条适合道路的 way")

    # 构建图
    G = build_graph(handler)
    print(f"图构建完成：{G.number_of_nodes()} 个节点，{G.number_of_edges()} 条有向边")

    # 获取所有节点列表（排序确保索引一致）
    all_nodes = sorted(G.nodes())
    node_to_idx = {node: idx for idx, node in enumerate(all_nodes)}

    n = len(all_nodes)
    if args.sample > 0 and args.sample < n:
        print(f"采样模式：只取前 {args.sample} 个节点计算")
        all_nodes = all_nodes[:args.sample]
        n = args.sample

    # 初始化三维列表：paths[i][j] = [node_id1, node_id2, ...] 或 None（无路径）
    paths = [[None for _ in range(n)] for _ in range(n)]

    print("开始计算所有对最短路径（按距离），这可能需要较长时间...")
    # 使用 NetworkX 的 all_pairs_shortest_path（基于 Dijkstra）
    for source_idx, source in enumerate(all_nodes):
        # 计算从 source 到所有目标的最短路径
        shortest_paths = nx.single_source_dijkstra_path(G, source, weight='length')
        for target_idx, target in enumerate(all_nodes):
            if target in shortest_paths:
                paths[source_idx][target_idx] = shortest_paths[target]

    # 输出 JSON
    with open(args.output_json, 'w', encoding='utf-8') as f:
        json.dump({
                "nodes": all_nodes,
                "coordinates": {str(node): handler.nodes[node] for node in all_nodes},  # 新增
                "paths": paths
        }, f, ensure_ascii=False, indent=2)

    print(f"完成！结果保存到 {args.output_json}")
    print("JSON 结构：{'nodes': [id1, id2, ...], 'paths': [[[path11], [path12], ...], ...]}")

if __name__ == '__main__':
    main()
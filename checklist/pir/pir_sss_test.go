package pir

import (
	"bytes"
	"checklist/pir/shamir-master"
	"checklist/psetggm"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"testing"
	"time"
)

type SingleClient struct {
	nRows       int
	RowLen      int
	setSize     int
	hints       []Row
	nHints      int
	randSource  *rand.Rand
	idxToSetIdx [][]uint32
	setIdxToIdx [][]uint32
	severgroup  int
}

type ClientManager struct {
	clients map[string]*SingleClient // 使用名称或ID作为键
}

var sssclients ClientManager
var noden = int(1488)
var path_max_len = int(161)

func TestSS(t *testing.T) {
	// sssclients.AddClient("share1")

}

// AddClient 添加新的客户端
func (cm *ClientManager) AddClient(id string, nRows, RowLen, setSize, nHints, severgroup int) *SingleClient {
	client := &SingleClient{
		nRows:       nRows,
		RowLen:      RowLen,
		setSize:     setSize,
		nHints:      nHints,
		severgroup:  severgroup,
		hints:       make([]Row, 0, nHints),
		randSource:  rand.New(rand.NewSource(time.Now().UnixNano())),
		idxToSetIdx: make([][]uint32, nRows),
		setIdxToIdx: make([][]uint32, setSize),
	}

	// 初始化切片
	for i := range client.idxToSetIdx {
		client.idxToSetIdx[i] = make([]uint32, 0)
	}
	for i := range client.setIdxToIdx {
		client.setIdxToIdx[i] = make([]uint32, 0)
	}

	cm.clients[id] = client
	return client
}

// 数组大小没有动态调整，根据需要改
func gen_perm(row uint32) ([15][10]uint32, [15][10]uint32) {
	var seed uint = 42
	permArrs := [15][10]uint32{}
	invPermArrs := [15][10]uint32{}
	for i := 0; i < 15; i++ {
		permArr := make([]uint32, row)
		invPermArr := make([]uint32, row)
		psetggm.SinglePermutation(seed, permArr, invPermArr, row)
		fmt.Printf("\n=== 排列数组 permArr ===")
		for j, val := range permArr {
			permArrs[i][j] = val
			fmt.Printf("[%d]", val)

		}

		fmt.Printf("=== 逆排列数组 invPermArr ===")
		for j, val := range invPermArr {
			fmt.Printf("[%d]", val)
			invPermArrs[i][j] = val
		}
	}
	return permArrs, invPermArrs

}

// 文中的ind函数，用于找到客户端认为的位置 not use
func getInd(num uint32, invPermArrs [15][10]uint32) (row, col uint32) {
	col = uint32(num / 10)
	fmt.Printf("col%d", col)
	var rowun uint32 = num - (col * 10) - 1
	fmt.Printf("rowun%d", rowun)
	fmt.Printf("%d", invPermArrs[col][rowun])
	return uint32(invPermArrs[col][rowun]), col
}
func TestSmain(t *testing.T) {
	//initclient
	file1_origin, err := os.Open("../graph/g.bin")
	data1, err := io.ReadAll(file1_origin)
	if err != nil {
		fmt.Print("读取原始数据失败")
		return
	}
	//     type StaticDB struct {
	// 	NumRows int
	// 	RowLen  int
	// 	Version int
	// 	FlatDb  []byte
	// }
	db := StaticDB{20, 3360, 0, data1}

	setSize := int(4)
	nHints := int(db.NumRows / setSize) //assuming this divides for now

	hints := make([]Row, nHints)
	hintsBuf := make([]byte, nHints*db.RowLen)

	permutations := make([]uint32, db.NumRows)
	inverse_permutations := make([]uint32, db.NumRows)
	//squash PRGKEY
	squash_rand := 0
	// for i := 0; i < len(req.RandSeed); i++ {
	// 	squash_rand += int(req.RandSeed[i])
	// }
	//start := time.Now()
	psetggm.SinglePassAnswer(db.FlatDb, db.NumRows, setSize, db.RowLen, hintsBuf, squash_rand, permutations, inverse_permutations)
	//elapsed := time.Since(start)

	for i := 0; i < nHints; i++ {
		hints[i] = Row(hintsBuf[db.RowLen*i : db.RowLen*(i+1)])
	}
	// fmt.Print(permutations)
	// fmt.Print(inverse_permutations)

	//query过程
	//确认查询在有效范围 20元素个数
	// i := int(1)
	// i = MathMod(i, 20)
	idxToSetIdx, setIdxToIdx := get_idxtosdx(permutations, inverse_permutations, 4, 5)
	fmt.Println("idxtoset")
	fmt.Print(idxToSetIdx)
	fmt.Println("settoidt")
	fmt.Print(setIdxToIdx)
	i0, i1, pos := findSIndex(16, setIdxToIdx)
	fmt.Printf("行%d列%d位置%d", i0, i1, pos)
	num_arr := swap_rand(5)
	fmt.Print(num_arr)
	refresh_buf := make([]byte, 3360)
	for j := uint32(0); j < 4; j++ {
		if int(j) == i0 {
			continue
		}
		num := idxToSetIdx[j][pos]
		real_id := j*5 + num
		swap_id := j*5 + idxToSetIdx[j][num_arr[j]]
		fmt.Print(swap_id)
		fmt.Print("<>")
		fmt.Println(real_id)
		query_data := query_node(int(real_id))
		refresh_data := query_node(int(swap_id))
		psetggm.FastXorInto(hints[pos], query_data, 3360)
		psetggm.FastXorInto(hints[num_arr[j]], query_data, 3360)
		psetggm.FastXorInto(refresh_buf, refresh_data, 3360)
		psetggm.FastXorInto(hints[num_arr[j]], refresh_data, 3360)
	}
	// fmt.Print(hints[pos])
	var node_data1 []int
	for i := 0; i < len(hints[pos]); i++ {
		num := binary.LittleEndian.Uint64(hints[pos][i : i+8])
		i = i + 7
		//i++还会+1
		// fmt.Print(int(num))
		node_data1 = append(node_data1, int(num))
	}
	fmt.Print(node_data1)
	psetggm.FastXorInto(hints[pos], refresh_buf, 3360)
	idxToSetIdx, setIdxToIdx = renew_idxs(pos, i0, num_arr, idxToSetIdx, setIdxToIdx)
	fmt.Print(idxToSetIdx)
	fmt.Print(setIdxToIdx)
	for j := 0; j < 5; j++ {
		// 验证hint生成逻辑
		check_hint := make([]byte, 3360)
		for i := uint32(0); i < 4; i++ {
			num := idxToSetIdx[i][j]
			real_id := i*5 + num
			check_hint_ind := query_node(int(real_id))
			xorBytes(check_hint, check_hint_ind)
		}
		// fmt.Print(check_hint)
		// fmt.Print(hints[0])
		fmt.Printf("验证hint%d生成逻辑: %v\n", j, bytes.Equal(check_hint, hints[j]))
	}
	//验证数据恢复过程
	// check_get_data := make([]byte, 3360)
	// check_get_data = hints[0]
	// for i := uint32(5); i < 20; i = i + 5 {
	// 	check_hint_ind := data1[permutations[i]*20*21*8+(i*20*21*8) : permutations[i]*20*21*8+(i*20*21*8)+3360]
	// 	// xorBytes(check_get_data, check_hint_ind)
	// 	//FastXorInto指令优化，一次16个
	// 	psetggm.FastXorInto(check_get_data, check_hint_ind, 3360)
	// }
	// fmt.Printf("a == b: %v\n", bytes.Equal(check_get_data, data1[permutations[0]*20*21*8:permutations[0]*20*21*8+3360]))
	// // idx0, idx1 := query_by_idx(16, nHints)
	// fmt.Printf("节点%d的位置在第%d行第%d列", 16, 16/5, inverse_permutations[16])

}

func get_idxtosdx(permutations, inverse_permutations []uint32, size, nHints int) (idxToSetIdx, setIdxToIdx [][]uint32) {
	idxToSetIdx = make([][]uint32, size) //change to uint16
	setIdxToIdx = make([][]uint32, size)

	ind := 0
	i := 0
	for ind < len(permutations) {

		//copying arrray into another, hopefully this is extremely fast but can benchmark later to see
		idxToSetIdx[i] = permutations[ind : ind+nHints]
		setIdxToIdx[i] = inverse_permutations[ind : ind+nHints]
		ind += nHints
		i += 1

	}
	return idxToSetIdx, setIdxToIdx
}

// 根据节点的编号找到数据的行列位置
//
//	func query_by_idx(idx, nhints int) (idx_0, idx_1 int) {
//		i0 := int(idx / nhints)
//		i1 := idx - (i0 * nhints)
//		return i0, i1
//	}
func swap_rand(dsize int) (num_a []uint32) {
	// 使用固定种子（用于测试，可重复的结果）
	source := rand.NewSource(41) // 固定种子
	r := rand.New(source)
	var num_arr []uint32

	// 生成可预测的随机数序列
	for i := 0; i < 4; i++ {
		num := r.Intn(dsize)
		// 将int转换为uint32
		num_arr = append(num_arr, uint32(num))
	}
	return num_arr
}

func xorBytes(dst, src []byte) {
	for i := range dst {
		dst[i] ^= src[i]
	}
}
func findSIndex(index int, setIdxToIdx [][]uint32) (index_0 int, index_1 int, pos int) {
	if index >= 20 {
		return -1, -1, -1
	}

	i0 := int(index / 5)
	i1 := index - (i0 * 5)

	return i0, i1, int(setIdxToIdx[i0][i1])

}
func ss_sever_answer(node_idx int) (answer_byte1_1, answer_byte1_2, answer_byte1_3 []byte) {
	node_num := int(20)
	file1_1, err := os.Open("../graph/share1_1.bin")
	file1_2, err := os.Open("../graph/share1_2.bin")
	file1_3, err := os.Open("../graph/share1_3.bin")
	if err != nil {
		return
	}
	data1_1, err := io.ReadAll(file1_1)
	data1_2, err := io.ReadAll(file1_2)
	data1_3, err := io.ReadAll(file1_3)
	if err != nil {
		return
	}
	start_idx := node_idx * node_num * (node_num + 1) * 9
	end_id := (node_idx + 1) * node_num * (node_num + 1) * 9
	answer_byte1_1 = data1_1[start_idx:end_id]
	answer_byte1_2 = data1_2[start_idx:end_id]
	answer_byte1_3 = data1_3[start_idx:end_id]
	return answer_byte1_1, answer_byte1_2, answer_byte1_3
	// for i := start_idx; i < end_id; i++ {
	// 	get_map := make(map[byte][]byte)
	// 	start := i * 9
	// 	start_d := start + 1
	// 	end_d := start + 9
	// 	get_map[data1_1[start]] = data1_1[start_d:end_d]
	// 	fmt.Print(data1_1[start:end_d])
	// 	fmt.Print(data1_2[start:end_d])
	// 	get_map[data1_2[start]] = data1_2[start_d:end_d]
	// 	get_map[data1_3[start]] = data1_3[start_d:end_d]
	// 	secret01, err := shamir.Combine(get_map)
	// 	if err != nil {
	// 		return
	// 	}
	// 	fmt.Print(secret01)
	// 	value2 := binary.LittleEndian.Uint64(secret01)
	// 	fmt.Println(int(value2))
	// }
	// for i := 0; i < node_num*node_num*(node_num+1); i++ {
	// 	get_map := make(map[byte][]byte)
	// 	start := i * 9
	// 	start_d := start + 1
	// 	end_d := start + 9
	// 	get_map[data1_1[start]] = data1_1[start_d:end_d]
	// 	fmt.Print(data1_1[start:end_d])
	// 	fmt.Print(data1_2[start:end_d])
	// 	get_map[data1_2[start]] = data1_2[start_d:end_d]
	// 	get_map[data1_3[start]] = data1_3[start_d:end_d]
	// 	secret01, err := shamir.Combine(get_map)
	// 	if err != nil {
	// 		return
	// 	}
	// 	fmt.Print(secret01)
	// 	value2 := binary.LittleEndian.Uint64(secret01)
	// 	fmt.Println(int(value2))
	// }
}
func get_secret(answer_byte1_1, answer_byte1_2, answer_byte1_3 []byte) (vsecret_value []byte) {
	var secret_value []byte
	for i := 0; i < 420; i++ {
		get_map := make(map[byte][]byte)
		start := i * 9
		start_d := start + 1
		end_d := start + 9
		get_map[answer_byte1_1[start]] = answer_byte1_1[start_d:end_d]
		// fmt.Print(answer_byte1_1[start:end_d])
		// fmt.Print(answer_byte1_2[start:end_d])
		get_map[answer_byte1_2[start]] = answer_byte1_2[start_d:end_d]
		get_map[answer_byte1_3[start]] = answer_byte1_3[start_d:end_d]
		secret01, err := shamir.Combine(get_map)
		if err != nil {
			return
		}
		// fmt.Print(secret01)
		// value2 := binary.LittleEndian.Uint64(secret01)
		secret_value = append(secret_value, secret01...)
		// fmt.Print(secret01)
		// fmt.Print(secret_value)
		// fmt.Print(int(value2))
	}
	return secret_value
}

// 获取node数据
func query_node(node_id int) (secret_v []byte) {
	byte1_1, byte1_2, byte1_3 := ss_sever_answer(node_id)
	secret_value := get_secret(byte1_1, byte1_2, byte1_3)
	// 检验数据正确传输
	// for i := 0; i < len(secret_value); i++ {
	// 	num := binary.LittleEndian.Uint64(secret_value[i : i+8])
	// 	i = i + 7
	// 	//i++还会+1
	// 	fmt.Print(int(num))
	// }
	return secret_value
}
func renew_idxs(pos, i0 int, randSwaps []uint32, idxToSetIdx, setIdxToIdx [][]uint32) (idx, sdx [][]uint32) {
	for i := 0; i < 4; i++ {
		if i == i0 {
			continue
		}
		temp1 := idxToSetIdx[i][pos]
		//can remove temp2 if not updatable
		temp2 := idxToSetIdx[i][randSwaps[i]]
		//5)
		idxToSetIdx[i][pos] = idxToSetIdx[i][randSwaps[i]]
		//6)
		idxToSetIdx[i][randSwaps[i]] = temp1
		//7)
		//for updatable: need to update new datastructure setIdxToIdx
		setIdxToIdx[i][temp1] = randSwaps[i]
		setIdxToIdx[i][temp2] = uint32(pos)
	}
	return idxToSetIdx, setIdxToIdx
}

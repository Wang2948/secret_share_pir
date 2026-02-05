package pir

import (
	"checklist/pir/shamir-master"
	"checklist/psetggm"
	crand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"time"

	// "path/filepath"
	"testing"
)

// 节点数和最长路径长度
var nodenum = int(1488)
var path_max_length = int(160)
var hints_length = int(480)

type SSMapClient struct {
	nRows  int
	RowLen int

	setSize int

	hints       []Row
	nHints      int
	randSource  *rand.Rand
	idxToSetIdx [][]uint32
	setIdxToIdx [][]uint32

	currVersion int
}

// NodeData 原始数据结构
type NodeData struct {
	Nodes       []int64              `json:"nodes"`
	Coordinates map[string][]float64 `json:"coordinates"`
}

// NodeConverter 节点转换器
type NodeConverter struct {
	nodeIDs     []string
	coordinates map[string][]float64
	idToIndex   map[string]int
}
type Config struct {
	AutoValidate bool    // 是否自动验证数据
	Tolerance    float64 // 默认容差
}

func TestSSMap(t *testing.T) {
	//不同的服务器数，数量为1的时候的singlepass方案，分1，2，3测试
	test_sever_num := 2
	//不同的节点数
	test_size_arr := [5]int{200, 500, 800, 1100, 1488}

	fileplain := "../graph/mapdatav2.bin"
	file1path1 := "../graph/sharemapv21_1.bin"
	file1path2 := "../graph/sharemapv21_2.bin"
	file1path3 := "../graph/sharemapv21_3.bin"
	//服务器组
	ssclient := &SSMapClient{}
	ssclient2 := &SSMapClient{}
	ssclient3 := &SSMapClient{}

	var data1_1 []byte
	var data1_2 []byte
	var data1_3 []byte
	for i := 0; i <= 4; i++ {
		test_datasize := test_size_arr[i]
		if test_sever_num >= 2 {
			nodenum = test_datasize
			data1_1 = ReadCube(file1path1, test_datasize, test_datasize, 480)
			fmt.Print(len(data1_1))
			data1_2 = ReadCube(file1path2, test_datasize, test_datasize, 480)
			data1_3 = ReadCube(file1path3, test_datasize, test_datasize, 480)
		} else {
			data1_1 = ReadCube(fileplain, test_datasize, test_datasize, 320)
			hints_length = 320
			nodenum = test_datasize
		}

		var elapsed0 time.Duration
		if test_sever_num == 3 {
			start0 := time.Now()
			ssclient.init_ssmclient(data1_1)
			ssclient2.init_ssmclient(data1_2)
			ssclient3.init_ssmclient(data1_3)
			elapsed0 = time.Since(start0)
		} else if test_sever_num == 2 {
			start0 := time.Now()
			ssclient.init_ssmclient(data1_1)
			ssclient2.init_ssmclient(data1_2)
			elapsed0 = time.Since(start0)
		} else if test_sever_num == 1 {
			start0 := time.Now()
			ssclient.init_ssmclient(data1_1)
			elapsed0 = time.Since(start0)
		}

		// start := time.Now()

		if test_sever_num == 3 {
			//3个服务器组的查询时间
			query_3_start := time.Now()
			for i := 0; i <= 1000; i++ {
				path_id := node_to_path(rand.Intn(nodenum), rand.Intn(nodenum))
				// fmt.Print(path_id)
				result_part1 := ssclient.query_ssmdata(path_id, data1_1)
				// fmt.Printf("验证第%d组查询结果: %v\n", 1, bytes.Equal(result_part1, data1_1[path_id*480:(path_id+1)*480]))
				// fmt.Println(result_part1)
				// fmt.Print(data1_1[path_id*480 : (path_id+1)*480])
				result_part2 := ssclient2.query_ssmdata(path_id, data1_2)
				// fmt.Printf("验证第%d组查询结果: %v\n", 2, bytes.Equal(result_part2, data1_2[path_id*480:(path_id+1)*480]))
				// fmt.Println(result_part2)
				result_part3 := ssclient3.query_ssmdata(path_id, data1_3)
				// fmt.Printf("验证第%d组查询结果: %v\n", 3, bytes.Equal(result_part3, data1_3[path_id*480:(path_id+1)*480]))

				get_map_secret(result_part1, result_part2, result_part3)
				// fmt.Println(result_part3)
				// fmt.Print(convertToSlice(result_final))

			}
			query_3_elapsed := time.Since(query_3_start)
			fmt.Printf("\n当前节点数%dquery毫秒: %.3f ms\n", nodenum, float64(query_3_elapsed.Nanoseconds())/1000000000)
			fmt.Printf("\n单个客户端初始化时间: %.3f ms\n", float64(elapsed0.Milliseconds()))
			// fmt.Printf("单次毫秒: %.3f ms\n", float64(elapsed.Milliseconds())/1000)
			fmt.Printf("服务器存储数据大小：%dB", len(data1_1))

			//更新测试
			loopCounts := [6]int{10, 50, 100, 120, 150, 200}
			
			for i := 0; i < len(loopCounts); i++ {
				var totaltime time.Duration
				currentCount := loopCounts[i]
				updatestart := time.Now()
				for i := 0; i <= currentCount; i++ {
					randomArray := generateRandomInt16Array(160, 0, 1488)
					// fmt.Print(randomArray)
					path_id := node_to_path(rand.Intn(nodenum), rand.Intn(nodenum))
					newdata1, newdata2, newdata3 := get_map_share(randomArray)
					start1 := time.Now()
					ssclient.update_ssmdata(path_id, data1_1, newdata1)
					ssclient2.update_ssmdata(path_id, data1_2, newdata2)
					ssclient3.update_ssmdata(path_id, data1_3, newdata3)
					elapsed1 := time.Since(start1)
                    totaltime += elapsed1
					// result_part1 := ssclient.query_ssmdata(path_id, data1_1)
					// result_part2 := ssclient2.query_ssmdata(path_id, data1_2)
					// result_part3 := ssclient3.query_ssmdata(path_id, data1_3)
					// result_final := get_map_secret(result_part1, result_part2, result_part3)
					// fmt.Print(convertToSlice(result_final))
				}
				updateelapsed := time.Since(updatestart)
				fmt.Printf("\n当前更新次数%d当前节点数%dupdate毫秒: %.3f ms\n", currentCount, nodenum, float64(updateelapsed.Nanoseconds())/1000000)
				fmt.Printf("\n单次更新毫秒: %.3f ms\n", currentCount, nodenum, float64(totaltime.Nanoseconds())/1000000*currentCount)
			}
		} else if test_sever_num == 2 {
			query_2_start := time.Now()
			for i := 0; i <= 1000; i++ {
				path_id := node_to_path(rand.Intn(nodenum), rand.Intn(nodenum))
				// fmt.Print(path_id)
				result_part1 := ssclient.query_ssmdata(path_id, data1_1)
				// fmt.Printf("验证第%d组查询结果: %v\n", 1, bytes.Equal(result_part1, data1_1[path_id*480:(path_id+1)*480]))
				// fmt.Println(result_part1)
				// fmt.Print(data1_1[path_id*480 : (path_id+1)*480])
				result_part2 := ssclient2.query_ssmdata(path_id, data1_2)
				get_map_secret_k(result_part1, result_part2)
				// fmt.Println(result_part3)
				// fmt.Print(convertToSlice(result_final))
				// fmt.Print(filterInt16Array(convertToSlice(result_final)))

			}
			query_2_elapsed := time.Since(query_2_start)
			fmt.Printf("\n当前节点数%dquery毫秒: %.3f ms\n", nodenum, float64(query_2_elapsed.Nanoseconds())/1000000000)
			fmt.Printf("\n单个客户端初始化时间: %.3f ms\n", float64(elapsed0.Milliseconds()))
			// fmt.Printf("单次毫秒: %.3f ms\n", float64(elapsed.Milliseconds())/1000)
			fmt.Printf("服务器存储数据大小：%dB", len(data1_1))
			var (
				totalLoop1Time time.Duration
				totalLoop2Time time.Duration
				totalCalls     int
			)
			for i := 0; i <= 1000; i++ {
				path_id := node_to_path(rand.Intn(nodenum), rand.Intn(nodenum))
				// fmt.Print(path_id)
				result_part1, loop1Time, loop2Time := ssclient.query_ssmdata_part(path_id, data1_1)
				totalLoop1Time += loop1Time
				totalLoop2Time += loop2Time
				totalCalls++
				// fmt.Printf("验证第%d组查询结果: %v\n", 1, bytes.Equal(result_part1, data1_1[path_id*480:(path_id+1)*480]))
				// fmt.Println(result_part1)
				// fmt.Print(data1_1[path_id*480 : (path_id+1)*480])
				result_part2 := ssclient2.query_ssmdata(path_id, data1_2)
				get_map_secret_k(result_part1, result_part2)
				// fmt.Println(result_part3)
				// fmt.Print(convertToSlice(result_final))
				// fmt.Print(filterInt16Array(convertToSlice(result_final)))

			}
			fmt.Printf("\n=== 调用方统计 ===\n")
			fmt.Printf("总调用次数: %d\n", totalCalls)
			fmt.Printf("循环1总时间: %v\n", totalLoop1Time)
			fmt.Printf("循环2总时间: %v\n", totalLoop2Time)
			if totalCalls > 0 {
				fmt.Printf("循环1平均: %v\n", totalLoop1Time/time.Duration(totalCalls))
				fmt.Printf("循环2平均: %v\n", totalLoop2Time/time.Duration(totalCalls))
				fmt.Printf("循环1占比: %.1f%%\n",
					float64(totalLoop1Time)/float64(totalLoop1Time+totalLoop2Time)*100)
			}
			var node_arr []int16
			node_arr = append(node_arr, int16(rand.Intn(nodenum)))
			node_arr = append(node_arr, int16(rand.Intn(nodenum)))
			fmt.Print(node_arr)
			for i := 0; i <= 2; i++ {
				node_arr = InsertAtInPlace(node_arr, 1, int16(rand.Intn(nodenum)))
				length := len(node_arr)
				var final_path []int16
				cplxstart := time.Now()
				for i := 0; i <= length-2; i++ {
					for j := 0; j <= 1000; j++ {
						path_id := node_to_path(int(node_arr[i]), int(node_arr[i+1]))
						// fmt.Print(path_id)
						result_part1 := ssclient.query_ssmdata(path_id, data1_1)
						// fmt.Printf("验证第%d组查询结果: %v\n", 1, bytes.Equal(result_part1, data1_1[path_id*480:(path_id+1)*480]))
						// fmt.Println(result_part1)
						// fmt.Print(data1_1[path_id*480 : (path_id+1)*480])
						result_part2 := ssclient2.query_ssmdata(path_id, data1_2)

						result_final := get_map_secret_k(result_part1, result_part2)
						// fmt.Println(result_part3)
						// fmt.Print(convertToSlice(result_final))
						final_path = append(final_path, filterInt16Array(convertToSlice(result_final))...)
						// fmt.Print(filterInt16Array(convertToSlice(result_final)))
						// fmt.Print(final_path)
					}
				}
				fmt.Printf("nodenum%d当前节点集：%d,途径节点数：%d", nodenum, node_arr, i+1)
				cplxelapsed := time.Since(cplxstart)
				fmt.Printf("\ncplxquery毫秒: %.3f ms\n", float64(cplxelapsed.Nanoseconds())/1000000000)

			}
		} else if test_sever_num == 1 {
			query_1_start := time.Now()
			for i := 0; i <= 1000; i++ {
				path_id := node_to_path(rand.Intn(nodenum), rand.Intn(nodenum))
				// fmt.Print(path_id)
				ssclient.query_ssmdata(path_id, data1_1)
				// result_final := result_part1
				// fmt.Println(result_part3)
				// fmt.Print(convertToSlice(result_final))
			}
			query_1_elapsed := time.Since(query_1_start)
			fmt.Printf("\n当前节点数%dquery毫秒: %.3f ms\n", nodenum, float64(query_1_elapsed.Nanoseconds())/1000000000)
			fmt.Printf("\n单个客户端初始化时间: %.3f ms\n", float64(elapsed0.Milliseconds()))
			// fmt.Printf("单次毫秒: %.3f ms\n", float64(elapsed.Milliseconds())/1000)
			fmt.Printf("服务器存储数据大小：%dB", len(data1_1))
		}

		fmt.Printf("\n当前节点数：%d", test_datasize)
		fmt.Printf("\n当服务器数：%d", test_sever_num)
		// fmt.Printf("\n1000次执行耗时: %v\n", elapsed)
		fmt.Printf("\n单个客户端初始化时间: %.3f ms\n", float64(elapsed0.Milliseconds()))
		// fmt.Printf("单次毫秒: %.3f ms\n", float64(elapsed.Milliseconds())/1000)
		fmt.Printf("服务器存储数据大小：%dB", len(data1_1))
	}
}

func (ssclient0 *SSMapClient) init_ssmclient(datas []byte) {
	db1 := StaticDB{nodenum * nodenum, hints_length, 0, datas}
	setSize := int(nodenum)
	nHints := int(db1.NumRows / setSize) //assuming this divides for now
	ssclient0.hints = make([]Row, nHints)
	hintsBuf := make([]byte, nHints*db1.RowLen)
	permutations := make([]uint32, db1.NumRows)
	inverse_permutations := make([]uint32, db1.NumRows)
	ssclient0.nRows = nodenum * nodenum
	ssclient0.RowLen = hints_length
	ssclient0.setSize = nodenum
	var buf [8]byte // 64位，可以截断为需要的位数
	if _, err := crand.Read(buf[:]); err != nil {
		return
	}

	// 转换为 32 位整数（避免溢出）
	seed_crand := binary.BigEndian.Uint64(buf[0:8])
	squash_rand := int(seed_crand)
	psetggm.SinglePassAnswer(db1.FlatDb, db1.NumRows, setSize, db1.RowLen, hintsBuf, squash_rand, permutations, inverse_permutations)

	for i := 0; i < nHints; i++ {
		ssclient0.hints[i] = Row(hintsBuf[db1.RowLen*i : db1.RowLen*(i+1)])
	}

	ssclient0.idxToSetIdx, ssclient0.setIdxToIdx = get_idxtosdx_map(permutations, inverse_permutations, nodenum, nodenum)
}

func ReadCube(filename string, width, height, depth int) []byte {
	const (
		originalWidth  = 1488
		originalHeight = 1488
	)

	file, err := os.Open(filename)
	data, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}
	var result []byte
	defer file.Close()
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			offset := int64(x*originalHeight + y)
			result = append(result, data[offset*int64(depth):(offset+1)*int64(depth)]...)

		}
	}

	return result
}

// 泛型版本（Go 1.18+）
func slicesEqual[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (ssclient *SSMapClient) query_ssmdata(path_id int, data1_1 []byte) (result []byte) {
	i0, _, pos := find_Map_Index(path_id, ssclient.setIdxToIdx)
	// fmt.Printf("行%d列%d位置%d】", i0, i1, pos)
	num_arr := swap_rand_map(nodenum)
	// fmt.Print(hints_length)
	refresh_buf := make([]byte, hints_length)
	for j := uint32(0); j < uint32(nodenum); j++ {
		if int(j) == i0 {
			continue
		}
		num := ssclient.idxToSetIdx[j][pos]
		real_id := j*uint32(nodenum) + num
		swap_id := j*uint32(nodenum) + ssclient.idxToSetIdx[j][num_arr[j]]
		query_data := data1_1[real_id*uint32(hints_length) : (real_id+1)*uint32(hints_length)]
		refresh_data := data1_1[swap_id*uint32(hints_length) : (swap_id+1)*uint32(hints_length)]
		psetggm.FastXorInto(ssclient.hints[pos], query_data, hints_length)
		psetggm.FastXorInto(ssclient.hints[num_arr[j]], query_data, hints_length)
		psetggm.FastXorInto(refresh_buf, refresh_data, hints_length)
		psetggm.FastXorInto(ssclient.hints[num_arr[j]], refresh_data, hints_length)

	}

	// for i := 0; i <= 480; i++ {
	// 	fmt.Printf("切片结果: %d", ssclient.hints[pos][i:i+1])
	// }
	part_ans := make([]byte, hints_length)
	copy(part_ans, ssclient.hints[pos])
	psetggm.FastXorInto(ssclient.hints[pos], refresh_buf, hints_length)
	ssclient.idxToSetIdx, ssclient.setIdxToIdx = renew_idxs_map(pos, i0, num_arr, ssclient.idxToSetIdx, ssclient.setIdxToIdx)
	return part_ans
}
func (ssclient *SSMapClient) query_ssmdata_part(path_id int, data1_1 []byte) (result []byte, loop1Time time.Duration, loop2Time time.Duration) {
	i0, _, pos := find_Map_Index(path_id, ssclient.setIdxToIdx)
	num_arr := swap_rand_map(nodenum)

	// 记录第一个循环的时间
	start1 := time.Now()
	for j := uint32(0); j < uint32(nodenum); j++ {
		if int(j) == i0 {
			continue
		}
		num := ssclient.idxToSetIdx[j][pos]
		real_id := j*uint32(nodenum) + num
		query_data := data1_1[real_id*uint32(hints_length) : (real_id+1)*uint32(hints_length)]
		psetggm.FastXorInto(ssclient.hints[pos], query_data, hints_length)
	}
	loop1Time = time.Since(start1)

	part_ans := make([]byte, hints_length)
	copy(part_ans, ssclient.hints[pos])

	// 记录第二个循环的时间
	start2 := time.Now()
	for j := uint32(0); j < uint32(nodenum); j++ {
		if int(j) == i0 {
			continue
		}
		num := ssclient.idxToSetIdx[j][pos]
		real_id := j*uint32(nodenum) + num
		swap_id := j*uint32(nodenum) + ssclient.idxToSetIdx[j][num_arr[j]]
		query_data := data1_1[real_id*uint32(hints_length) : (real_id+1)*uint32(hints_length)]
		refresh_data := data1_1[swap_id*uint32(hints_length) : (swap_id+1)*uint32(hints_length)]
		psetggm.FastXorInto(ssclient.hints[num_arr[j]], query_data, hints_length)
		psetggm.FastXorInto(ssclient.hints[pos], refresh_data, hints_length)
		psetggm.FastXorInto(ssclient.hints[num_arr[j]], refresh_data, hints_length)
	}
	loop2Time = time.Since(start2)

	ssclient.idxToSetIdx, ssclient.setIdxToIdx = renew_idxs_map(pos, i0, num_arr, ssclient.idxToSetIdx, ssclient.setIdxToIdx)
	return part_ans, loop1Time, loop2Time
}

func (ssclient *SSMapClient) update_ssmdata(path_id int, origin_data, new_data []byte) {
	i0, _, pos := find_Map_Index(path_id, ssclient.setIdxToIdx)
	// fmt.Printf("行%d列%d位置%d】", i0, i1, pos)
	num := ssclient.idxToSetIdx[i0][pos]
	real_id := uint32(i0)*uint32(nodenum) + num
	delete_data := origin_data[real_id*uint32(hints_length) : (real_id+1)*uint32(hints_length)]
	psetggm.FastXorInto(ssclient.hints[pos], delete_data, hints_length)
	psetggm.FastXorInto(ssclient.hints[pos], new_data, hints_length)
	copy(origin_data[real_id*uint32(hints_length):(real_id+1)*uint32(hints_length)], new_data)
	// for i := 0; i <= 480; i++ {
	// 	fmt.Printf("切片结果: %d", ssclient.hints[pos][i:i+1])
	// }
}

func get_map_secret(answer_byte1_1, answer_byte1_2, answer_byte1_3 []byte) (vsecret_value []byte) {
	var secret_value []byte
	for i := 0; i < path_max_length; i++ {
		get_map := make(map[byte][]byte)
		start := i * 3
		start_d := start + 1
		end_d := start + 3
		get_map[answer_byte1_1[start]] = answer_byte1_1[start_d:end_d]
		// fmt.Print(answer_byte1_1[start:end_d])
		// fmt.Print(answer_byte1_2[star11410809141148416022381480142143888886887144145361574366575318102880t:end_d])
		get_map[answer_byte1_2[start]] = answer_byte1_2[start_d:end_d]
		get_map[answer_byte1_3[start]] = answer_byte1_3[start_d:end_d]
		secret01, err := shamir.Combine(get_map)
		if err != nil {
			return
		}
		// fmt.Print(secret01)
		// value2 := binary.LittleEndian.Uint64(secret01)
		secret_value = append(secret_value, secret01...)
		// num, _ := bytesToInt16_map(secret01, binary.LittleEndian)
		// fmt.Printf("%d", num)
		// fmt.Print(secret01)
		// fmt.Print(secret_value)
		// fmt.Print(int(value2))
	}

	return secret_value
}
func get_map_secret_k(answer_byte1_1, answer_byte1_2 []byte) (vsecret_value []byte) {
	var secret_value []byte
	for i := 0; i < path_max_length; i++ {
		get_map := make(map[byte][]byte)
		start := i * 3
		start_d := start + 1
		end_d := start + 3
		get_map[answer_byte1_1[start]] = answer_byte1_1[start_d:end_d]
		// fmt.Print(answer_byte1_1[start:end_d])
		// fmt.Print(answer_byte1_2[star11410809141148416022381480142143888886887144145361574366575318102880t:end_d])
		get_map[answer_byte1_2[start]] = answer_byte1_2[start_d:end_d]
		secret01, err := shamir.Combine(get_map)
		if err != nil {
			return
		}
		// fmt.Print(secret01)
		// value2 := binary.LittleEndian.Uint64(secret01)
		secret_value = append(secret_value, secret01...)
		// num, _ := bytesToInt16_map(secret01, binary.LittleEndian)
		// fmt.Printf("%d", num)
		// fmt.Print(secret01)
		// fmt.Print(secret_value)
		// fmt.Print(int(value2))
	}

	return secret_value
}
func get_map_share(datas []int16) (data1, data2, data3 []byte) {
	var data1_1 []byte
	var data1_2 []byte
	var data1_3 []byte
	for v := 0; v < path_max_length; v++ {
		// fmt.Print(matix[i][j][v])
		crr_data := datas[v]
		crr_byte := int16ToBytes(crr_data, binary.LittleEndian)
		crr_shares, err0 := shamir.Split(crr_byte, 3, 2)
		if err0 != nil {
			return
		}
		// fmt.Print(crr_shares)
		i := int(0)
		k_arr := make([]byte, 3)
		for k, _ := range crr_shares {
			// fmt.Println(k, v)
			k_arr[i] = k
			i++
		}

		data1_1 = append(data1_1, k_arr[0])
		data1_1 = append(data1_1, crr_shares[k_arr[0]]...)
		data1_2 = append(data1_2, k_arr[1])
		data1_2 = append(data1_2, crr_shares[k_arr[1]]...)
		data1_3 = append(data1_3, k_arr[2])
		data1_3 = append(data1_3, crr_shares[k_arr[2]]...)
		i++

	}
	return data1_1, data1_2, data1_3
}

// func ssmap_sever_answer(path_idx int) (answer_byte1_1, answer_byte1_2, answer_byte1_3 []byte) {
// 	start_idx := path_idx * (path_max_length) * 3
// 	end_id := (path_idx + 1) * (path_max_length) * 3
// 	// fmt.Print(start_idx)
// 	answer_byte1_1 = data1_1[start_idx:end_id]
// 	answer_byte1_2 = data1_2[start_idx:end_id]
// 	answer_byte1_3 = data1_3[start_idx:end_id]

// 	return answer_byte1_1, answer_byte1_2, answer_byte1_3

// }
func bytesToint16(b []byte, byteOrder binary.ByteOrder) (int16, error) {
	if len(b) < 2 {
		return 0, fmt.Errorf("字节长度不足，需要2字节，得到%d字节", len(b))
	}
	return int16(byteOrder.Uint16(b)), nil
}
func get_idxtosdx_map(permutations, inverse_permutations []uint32, size, nHints int) (idxToSetIdx, setIdxToIdx [][]uint32) {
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

func find_Map_Index(index int, setIdxToIdx [][]uint32) (index_0 int, index_1 int, pos int) {
	i0 := int(index / nodenum)
	i1 := index - (i0 * nodenum)

	return i0, i1, int(setIdxToIdx[i0][i1])

}

// func query_node_map(path_id int) (secret_v []byte) {
// 	byte1_1, byte1_2, byte1_3 := ssmap_sever_answer(path_id)
// 	secret_value := get_map_secret(byte1_1, byte1_2, byte1_3)
// 	// 检验数据正确传输
// 	// for i := 0; i < len(secret_value); i++ {
// 	// 	num := binary.LittleEndian.Uint64(secret_value[i : i+8])
// 	// 	i = i + 7
// 	// 	//i++还会+1
// 	// 	fmt.Print(int(num))
// 	// }
// 	// fmt.Print(bytesToInt16_map(secret_value[0:2], binary.LittleEndian))
// 	// fmt.Print(len(secret_value))
// 	return secret_value
// }

// func query_node_map(path_id int) (secret_v []byte) {
// 	byte1_1, byte1_2, byte1_3 := ssmap_sever_answer(path_id)
// 	secret_value := get_map_secret(byte1_1, byte1_2, byte1_3)

// 	// 打印原始secret_value长度
// 	// fmt.Printf("原始secret_value长度: %d\n", len(secret_value))

// 	// 创建新的slice，长度增加14字节（7个int16）
// 	newSecretValue := make([]byte, len(secret_value)+30)

// 	// 复制原始数据
// 	copy(newSecretValue, secret_value)

// 	// 在末尾添加7个int16的-1
// 	for i := 0; i < 15; i++ {
// 		// 计算写入位置
// 		pos := len(secret_value) + i*2
// 		// 写入-1（int16，小端序）
// 		binary.LittleEndian.PutUint16(newSecretValue[pos:], uint16(0xFFFF))
// 	}

//		// fmt.Printf("处理后secret_value长度: %d\n", len(newSecretValue))
//		return newSecretValue
//	}
func bytesToInt16_map(b []byte, byteOrder binary.ByteOrder) (int16, error) {
	if len(b) < 2 {
		return 0, fmt.Errorf("字节长度不足，需要2字节，得到%d字节", len(b))
	}
	return int16(byteOrder.Uint16(b)), nil
}
func renew_idxs_map(pos, i0 int, randSwaps []uint32, idxToSetIdx, setIdxToIdx [][]uint32) (idx, sdx [][]uint32) {
	for i := 0; i < nodenum; i++ {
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
func swap_rand_map(dsize int) (num_a []uint32) {
	// 使用固定种子（用于测试，可重复的结果）
	source := rand.NewSource(41) // 固定种子
	r := rand.New(source)
	var num_arr []uint32

	// 生成可预测的随机数序列
	for i := 0; i < nodenum; i++ {
		num := r.Intn(dsize)
		// 将int转换为uint32
		num_arr = append(num_arr, uint32(num))
	}
	return num_arr
}
func convertToSlice(data []byte) []int16 {
	// 计算需要多少int16元素（向上取整）
	elementCount := (len(data) + 1) / 2
	result := make([]int16, elementCount)

	for i := 0; i < len(data); i += 2 {
		idx := i / 2

		if i+1 >= len(data) {
			// 最后一个单独的字节，设为-1
			result[idx] = -1
			break
		}

		twoBytes := data[i : i+2]
		val, err := bytesToInt16_map(twoBytes, binary.LittleEndian)
		if err != nil {
			fmt.Printf("转换错误 at index %d: %v\n", i, err)
			result[idx] = 0 // 错误时设为0
			continue
		}
		result[idx] = val
	}

	return result
}
func node_to_path(start, end int) (path_id int) {
	path_id = start*nodenum + end
	return path_id
}
func int16ToBytes(value int16, byteOrder binary.ByteOrder) []byte {
	buf := make([]byte, 2) // int16占2个字节
	byteOrder.PutUint16(buf, uint16(value))
	return buf
}
func generateRandomInt16Array(count int, min, max int16) []int16 {
	// 创建本地随机数生成器
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	result := make([]int16, count)

	// 计算范围
	rangeSize := int(max - min + 1)

	for i := 0; i < count; i++ {
		// 生成 min 到 max 之间的随机数
		result[i] = min + int16(rng.Intn(rangeSize))
	}

	return result
}

// NewNodeConverter 从JSON文件创建转换器
func NewNodeConverter(filePath string) (*NodeConverter, error) {
	return NewNodeConverterWithConfig(filePath, Config{
		AutoValidate: true,
		Tolerance:    1e-6,
	})
}

// NewNodeConverterWithConfig 使用配置从JSON文件创建转换器
func NewNodeConverterWithConfig(filePath string, config Config) (*NodeConverter, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	var nodeData NodeData
	err = json.Unmarshal(data, &nodeData)
	if err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return NewNodeConverterFromData(&nodeData, config)
}

// NewNodeConverterFromData 从数据创建转换器
func NewNodeConverterFromData(data *NodeData, config Config) (*NodeConverter, error) {
	converter := &NodeConverter{
		nodeIDs:     make([]string, len(data.Nodes)),
		coordinates: data.Coordinates,
		idToIndex:   make(map[string]int),
	}

	// 将int64 ID转换为字符串
	for i, id := range data.Nodes {
		idStr := strconv.FormatInt(id, 10)
		converter.nodeIDs[i] = idStr
	}

	// 构建映射关系
	for i, idStr := range converter.nodeIDs {
		if config.AutoValidate {
			if _, exists := converter.coordinates[idStr]; !exists {
				return nil, fmt.Errorf("节点ID %s 在coordinates中不存在", idStr)
			}
		}
		converter.idToIndex[idStr] = i
	}

	return converter, nil
}

// NewEmptyNodeConverter 创建空转换器
func NewEmptyNodeConverter() *NodeConverter {
	return &NodeConverter{
		nodeIDs:     []string{},
		coordinates: make(map[string][]float64),
		idToIndex:   make(map[string]int),
	}
}

// ========== 基础转换方法 ==========

// IndexToID 序号转ID
func (nc *NodeConverter) IndexToID(index int) (string, error) {
	if index < 0 || index >= len(nc.nodeIDs) {
		return "", fmt.Errorf("序号 %d 越界，有效范围: 0-%d", index, len(nc.nodeIDs)-1)
	}
	return nc.nodeIDs[index], nil
}

// IDToIndex ID转序号
func (nc *NodeConverter) IDToIndex(id interface{}) (int, error) {
	idStr := nc.idToString(id)
	if index, exists := nc.idToIndex[idStr]; exists {
		return index, nil
	}
	return -1, fmt.Errorf("节点ID '%v' 不存在", id)
}

// GetCoordByIndex 通过序号获取坐标
func (nc *NodeConverter) GetCoordByIndex(index int) ([]float64, error) {
	id, err := nc.IndexToID(index)
	if err != nil {
		return nil, err
	}
	return nc.GetCoordByID(id)
}

// GetCoordByID 通过ID获取坐标
func (nc *NodeConverter) GetCoordByID(id interface{}) ([]float64, error) {
	idStr := nc.idToString(id)
	if coord, exists := nc.coordinates[idStr]; exists {
		return coord, nil
	}
	return nil, fmt.Errorf("节点ID '%v' 不存在", id)
}
func (nc *NodeConverter) idToString(id interface{}) string {
	switch v := id.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v)
	}
}
func filterInt16Array(arr []int16) []int16 {
	result := []int16{}
	for _, v := range arr {
		if v != -1 {
			result = append(result, v)
		}
	}
	return result
}
func InsertAtInPlace[T any](arr []T, index int, value T) []T {
	if index < 0 || index > len(arr) {
		return arr
	}

	// 先在末尾添加一个零值
	arr = append(arr, *new(T))

	// 向右移动元素
	copy(arr[index+1:], arr[index:len(arr)-1])

	// 插入新值
	arr[index] = value

	return arr
}

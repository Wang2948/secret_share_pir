package graph

import (
	// "bytes"
	"bufio"
	"encoding/binary"
	"fmt"
	"graph/shamir-master"
	"io"
	"os"
	"testing"
)

func TestMap(t *testing.T) {
	inputFile := "mapdata.bin"
	outputFile := "mapdatav2.bin"

	// 打开输入文件
	inFile, err := os.Open(inputFile)
	if err != nil {
		fmt.Printf("无法打开输入文件: %v\n", err)
		return
	}
	defer inFile.Close()

	// 创建输出文件
	outFile, err := os.Create(outputFile)
	if err != nil {
		fmt.Printf("无法创建输出文件: %v\n", err)
		return
	}
	defer outFile.Close()

	// 使用缓冲写入器提高性能
	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	const blockSize = 322
	const bytesToRemove = 2
	const newBlockSize = blockSize - bytesToRemove

	buffer := make([]byte, blockSize)
	stats := struct {
		blocks, read, written int
	}{}

	for {
		n, err := inFile.Read(buffer)
		if err != nil && err != io.EOF {
			fmt.Printf("读取文件时出错: %v\n", err)
			return
		}

		if n == 0 {
			break
		}

		stats.blocks++
		stats.read += n

		// 处理完整块
		if n == blockSize {
			_, err = writer.Write(buffer[:newBlockSize])
			if err != nil {
				fmt.Printf("写入文件时出错: %v\n", err)
				return
			}
			stats.written += newBlockSize
		} else {
			// 处理文件末尾的不完整块
			fmt.Printf("处理不完整块: %d 字节\n", n)
			if n > bytesToRemove {
				_, err = writer.Write(buffer[:n-bytesToRemove])
				if err != nil {
					fmt.Printf("写入文件时出错: %v\n", err)
					return
				}
				stats.written += n - bytesToRemove
			}
		}
	}

	// 输出处理结果
	fmt.Printf("处理完成！\n")
	fmt.Printf("处理了 %d 个数据块\n", stats.blocks)
	fmt.Printf("输入文件大小: %d 字节\n", stats.read)
	fmt.Printf("输出文件大小: %d 字节\n", stats.written)
	fmt.Printf("删除了 %d 字节\n", stats.read-stats.written)
	fmt.Printf("输出文件: %s\n", outputFile)
	// path_arr, err := Read3DArrayMethod1("mapdata.bin", 1488, 1488, 161)
	// if err != nil && err != io.EOF {
	// 	fmt.Print("failed to read file")

	// }
	// fmt.Print(path_arr[0][1])
	// map_share(path_arr, 1488, 161)
	// file1_1, err := os.Open("sharemap1_1.bin")
	// file1_2, err := os.Open("sharemap1_2.bin")
	// file1_3, err := os.Open("sharemap1_3.bin")
	// if err != nil {
	// 	return
	// }
	// data1_1, err := io.ReadAll(file1_1)
	// data1_2, err := io.ReadAll(file1_2)
	// data1_3, err := io.ReadAll(file1_3)
	// if err != nil {
	// 	return
	// }
	// startid := 0
	// for i := 0; i < 161; i++ {
	// 	get_map := make(map[byte][]byte)
	// 	startid = 718704 + 161*6 + i*3
	// 	get_map[data1_1[startid]] = data1_1[startid+1 : startid+3]
	// 	// fmt.Print(data1_1[startid+0 : startid+3])
	// 	// fmt.Print(data1_2[startid+0 : startid+3])
	// 	get_map[data1_2[startid+0]] = data1_2[startid+1 : startid+3]
	// 	get_map[data1_3[startid+0]] = data1_3[startid+1 : startid+3]
	// 	secret01, _ := shamir.Combine(get_map)
	// 	// fmt.Print(secret01)
	// 	valLittle, _ := bytesToInt16(secret01, binary.LittleEndian)
	// 	fmt.Print(valLittle)
	// }
}

func Read3DArrayMethod1(filename string, dimX, dimY, dimZ int) ([][][]int16, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	totalElements := dimX * dimY * dimZ

	// 创建一维切片来存储所有数据
	flatData := make([]int16, totalElements)

	// 一次性读取所有数据
	err = binary.Read(file, binary.LittleEndian, &flatData)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	// 将一维数据转换为三维数组
	data3D := make([][][]int16, dimX)
	idx := 0

	for x := 0; x < dimX; x++ {
		data3D[x] = make([][]int16, dimY)
		for y := 0; y < dimY; y++ {
			data3D[x][y] = make([]int16, dimZ)
			for z := 0; z < dimZ; z++ {
				data3D[x][y][z] = flatData[idx]
				idx++
			}
		}
	}

	return data3D, nil
}

func map_share(matix [][][]int16, nodenum, path_max_length int) {
	file1, err := os.Create("sharemapv21_1.bin")
	file2, err := os.Create("sharemapv21_2.bin")
	file3, err := os.Create("sharemapv21_3.bin")
	if err != nil {
		return
	}
	//[i][j][v] int
	for i := 0; i < nodenum; i++ {
		fmt.Printf("共享节点[%d]", i)
		for j := 0; j < nodenum; j++ {

			for v := 0; v < path_max_length; v++ {
				// fmt.Print(matix[i][j][v])
				crr_data := matix[i][j][v]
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

				binary.Write(file1, binary.LittleEndian, k_arr[0])
				binary.Write(file1, binary.LittleEndian, crr_shares[k_arr[0]])

				binary.Write(file2, binary.LittleEndian, k_arr[1])
				binary.Write(file2, binary.LittleEndian, crr_shares[k_arr[1]])

				binary.Write(file3, binary.LittleEndian, k_arr[2])
				binary.Write(file3, binary.LittleEndian, crr_shares[k_arr[2]])
				i++

			}
			// fmt.Printf("node%d to node%d distance is %d||\n", i, j, matix[i][j][0])
		}
	}
	fmt.Print("份额生成完成")
}
func int16ToBytes(value int16, byteOrder binary.ByteOrder) []byte {
	buf := make([]byte, 2) // int16占2个字节
	byteOrder.PutUint16(buf, uint16(value))
	return buf
}
func bytesToInt16(b []byte, byteOrder binary.ByteOrder) (int16, error) {
	if len(b) < 2 {
		return 0, fmt.Errorf("字节长度不足，需要2字节，得到%d字节", len(b))
	}
	return int16(byteOrder.Uint16(b)), nil
}

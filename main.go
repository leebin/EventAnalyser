package main

//dir *.dat /S/b >filename.txt
import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var queriedDirs sync.Map

var fileInfoMap []string

// 从源文件中截取二进制数据并保存到目标文件
func extractBinary(sourcePath, targetPath string, startPos, length int64) error {

	// 检查文件是否存在
	if exists, err := fileExists(sourcePath); err == nil && exists {
		fmt.Println("文件存在:", sourcePath)
	} else {
		// 文件不存在，尝试查找上一级目录
		dirPath := filepath.Dir(sourcePath)
		upperDirPath := filepath.Dir(dirPath)                  // 获取上一级目录的路径
		fileName := filepath.Base(sourcePath)                  // 获取文件名
		upperFilePath := filepath.Join(upperDirPath, fileName) // 拼接上一级目录与文件名

		if exists, err := fileExists(upperFilePath); err == nil && exists {
			fmt.Println("文件在上一级目录中存在:", upperFilePath)
			sourcePath = upperFilePath
		} else {
			fmt.Println("文件不存在，且在上一级目录中也未找到:", sourcePath)
		}
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %w", err)
	}
	defer source.Close()

	_, err = source.Seek(startPos*16, io.SeekStart)
	if err != nil {
		return fmt.Errorf("定位起始位置失败: %w", err)
	}

	target, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer target.Close()

	written, err := io.CopyN(target, source, length*16)
	if err != nil && err != io.EOF {
		return fmt.Errorf("复制数据失败: %w", err)
	}
	fmt.Printf("实际写入: %d 字节\n", written)
	return nil
}

// 搜索指定后缀的文件
func searchFilesBySuffix(root, suffix string) error {
	// 遍历目录
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// 忽略目录
		if info.IsDir() {
			return nil
		}
		// 检查文件后缀
		if strings.HasSuffix(strings.ToLower(info.Name()), suffix) {

			if !strings.Contains(path, "diagnosis") {
				fmt.Println("找到文件:", path)
				fileNameWithoutExt := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
				userid := strings.TrimSuffix(fileNameWithoutExt, filepath.Ext(fileNameWithoutExt))
				if !isQueried(userid) {
					fileInfoMap = append(fileInfoMap, path)
				} else {
					fmt.Println("已经抽取:", path)
				}
			}
			//saveTextToDir("./", filepath.Dir(path))
			// 使用strings.TrimSuffix去除扩展名（如果存在）
		}
		return nil
	})
	return err
}

// 保存文本到指定目录
func saveTextToDir(dir, text string) error {
	// 创建目录

	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}
	// 生成文件名
	filePath := filepath.Join(dir, "output.txt")

	// 写入文本
	filer, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer filer.Close()
	b := !isQueried(text)
	if b {
		_, err = filer.WriteString(text + "\r\n")
		if err != nil {
			fmt.Println("写入失败:", err)
			return err
		}
		fmt.Println("文本已保存到:", filePath)
	}
	// 写入内容

	return nil
}

// 读取文件并存储行内容到sync.Map
func isscan(filePath string) {
	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("打开文件失败:", err)
		return
	}
	defer file.Close()

	// 创建扫描器
	scanner := bufio.NewScanner(file)
	// 按行读取
	for scanner.Scan() {
		line := scanner.Text()
		queriedDirs.Store(line, true)
		fmt.Println("行内容:", line)
	}
	// 检查错误
	if err := scanner.Err(); err != nil {
		fmt.Println("读取错误:", err)
	}
}

// 检查目录是否已查询过
func isQueried(dir string) bool {
	_, ok := queriedDirs.Load(dir)
	return ok
}

func checkTypePath(Path string) error {

	// 使用Stat检查目录是否存在
	dirPath := filepath.Dir(Path)
	_, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		// 如果目录不存在，使用MkdirAll创建多层目录
		err := os.MkdirAll(dirPath, 0755) // 0755是权限设置，你可以根据需要修改
		if err != nil {
			fmt.Println("建立目录错误:", err)
		}
	} else {
		fmt.Println("目录存在:", err)
	}
	return nil
}

// 主函数
func main() {

	//传入扫描目录
	if len(os.Args) > 1 {
		fmt.Println("参数1:", os.Args[1])
	}
	//检索根目录
	root := ""
	if len(os.Args) > 1 {
		root = os.Args[1]
	} else {
		root = "E:\\PWYL\\data\\2025\\11"
	}
	//后缀名
	suffix := ".uevt"
	//记录扫描过的文
	outfilePath := "./output.txt"

	// 检查文件是否存在
	_, err := os.Stat(outfilePath)
	if err == nil {
		fmt.Println("文件存在:", outfilePath)

		isscan(outfilePath)
	} else if os.IsNotExist(err) {
		fmt.Println("文件不存在:", outfilePath)
	} else {
		fmt.Println("检查失败:", err)
	}

	err1 := searchFilesBySuffix(root, suffix)
	if err1 != nil {

		fmt.Println(err1)
	}

	for _, val := range fileInfoMap {
		fmt.Printf("元素：%s\n", filepath.Dir(val))
		fmt.Printf("元素：%s\n", val)
		filePath := filepath.Dir(val)
		tempFile := val

		content, err := os.ReadFile(tempFile)
		if err != nil {

			fmt.Printf("读取文件失败：%v\n", err)
			return
		}
		data := string(content)
		lines := strings.Split(data, "\n")

		fileNameWithExt := filepath.Base(val)
		// 使用strings.TrimSuffix去除扩展名（如果存在）
		fileNameWithoutExt := strings.TrimSuffix(fileNameWithExt, filepath.Ext(fileNameWithExt))
		fmt.Printf("数据文件：%s\n", fileNameWithoutExt)
		userid := strings.TrimSuffix(fileNameWithoutExt, filepath.Ext(fileNameWithoutExt))

		for _, line := range lines {
			if len(line) > 10 {

				parts := strings.Split(line, ", ")
				if parts[1] != "0" && parts[1] != "1" && parts[1] != "-1" {
					intFields := make([]string, 4)
					intFields[0] = strings.TrimSpace(parts[1])
					intFields[1] = strings.TrimSpace(parts[2])
					intFields[2] = strings.TrimSpace(parts[3])
					intFields[3] = strings.TrimSpace(parts[4])
					// 解析时间字段
					srcPath := strings.Join([]string{filePath, fileNameWithoutExt}, "/") // 源二进制文件路径
					start, _ := strconv.ParseInt(intFields[1], 10, 64)
					// 抽取保存文件
					dstPath := strings.Join([]string{"d:/pwFragment", parts[1], userid, fmt.Sprint(start) + ".dat"}, "/")
					length := int64(2500) // 截取 1024 字节

					b := checkTypePath(dstPath)
					if b == nil {
						if err := extractBinary(srcPath, dstPath, start, length); err != nil {
							fmt.Printf("截取失败：%v\n", err)
						} else {
							fmt.Printf("截取成功：%s\n", parts[1])
						}
					}

				}

			}

		}
		saveTextToDir("./", userid)
	}

}
func fileExists(filePath string) (bool, error) {
	_, err := os.Stat(filePath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err // 非不存在错误，返回错误
}

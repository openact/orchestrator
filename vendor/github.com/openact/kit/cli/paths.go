// kit/cli/paths.go
package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

// PathResolver 路径解析器（无状态）
type PathResolver struct {
	baseDir string // 基础目录（用于解析相对路径）
}

// NewPathResolver 创建路径解析器
func NewPathResolver(baseDir string) (*PathResolver, error) {
	if baseDir == "" {
		var err error
		baseDir, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get working directory: %w", err)
		}
	}

	return &PathResolver{baseDir: baseDir}, nil
}

// ResolveDirPath 解析目录路径
//
// 逻辑：
//   - 绝对路径：直接返回
//   - 相对路径：基于 baseDir 解析
//   - createIfNotExist: 是否自动创建目录
func (r *PathResolver) ResolveDirPath(dir string, createIfNotExist bool) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("directory path is required")
	}

	// 解析为绝对路径
	resolved := dir
	if !filepath.IsAbs(dir) {
		resolved = filepath.Join(r.baseDir, dir)
	}

	// 创建目录（如果需要）
	if createIfNotExist {
		if err := os.MkdirAll(resolved, 0755); err != nil {
			return "", fmt.Errorf("failed to create directory %s: %w", resolved, err)
		}
	}

	return resolved, nil
}

// ResolveFilePath 解析文件路径
//
// 逻辑：
//   - 绝对路径：直接返回
//   - 相对路径：
//   - 如果指定了 dir，则基于 dir 解析
//   - 否则基于 baseDir 解析
func (r *PathResolver) ResolveFilePath(file, dir string) (string, error) {
	if file == "" {
		return "", fmt.Errorf("file path is required")
	}

	// 绝对路径：直接返回
	if filepath.IsAbs(file) {
		return file, nil
	}

	// 确定基准目录
	baseDir := r.baseDir
	if dir != "" {
		if filepath.IsAbs(dir) {
			baseDir = dir
		} else {
			baseDir = filepath.Join(r.baseDir, dir)
		}
	}

	return filepath.Join(baseDir, file), nil
}

// ResolveOutputPath 解析输出文件路径（支持自动扩展名）
//
// 逻辑：
//   - 如果 file 为空，只创建输出目录
//   - 如果 file 没有扩展名，自动添加 defaultExt
//   - 自动创建输出目录
func (r *PathResolver) ResolveOutputPath(file, dir, defaultExt string) (string, error) {
	// 1. 确定输出目录
	outputDir := dir
	if dir != "" && !filepath.IsAbs(dir) {
		outputDir = filepath.Join(r.baseDir, dir)
	}

	// 2. 如果没有指定输出文件，只创建目录
	if file == "" {
		if outputDir == "" {
			return "", nil
		}
		return "", os.MkdirAll(outputDir, 0755)
	}

	// 3. 自动添加扩展名
	if filepath.Ext(file) == "" && defaultExt != "" {
		file += defaultExt
	}

	// 4. 解析输出文件路径
	var outputPath string
	if filepath.IsAbs(file) {
		outputPath = file
		outputDir = filepath.Dir(file)
	} else {
		if outputDir == "" {
			outputDir = r.baseDir
		}
		outputPath = filepath.Join(outputDir, file)
	}

	// 5. 创建输出目录
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	return outputPath, nil
}

// EnsureFileExists 检查文件是否存在
func (r *PathResolver) EnsureFileExists(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", path)
	}
	return nil
}

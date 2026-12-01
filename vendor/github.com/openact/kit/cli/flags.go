// kit/cli/flags.go
package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	createDir  = true
	skipCreate = false

	// DefaultWorkDirName WorkDir 在 OutputDir 内的子目录名（固定值）
	DefaultWorkDirName = ".work"
)

// CommonFlags 通用命令行参数
//
// 目录分类：
//   - ConfigDir/InputDir: 用户控制的输入目录（只读）
//   - TaskFile: 任务定义文件（Excel，包含配置+输入+结果，可读写）
//   - OutputDir: 应用程序管理的输出目录（读写）
//   - WorkDir: 自动创建在 OutputDir/.work/ 下（临时文件，可清理）
type CommonFlags struct {
	// ============================================
	// 用户控制的输入路径（只读）
	// ============================================
	ConfigDir  string // 系统配置文件目录（默认：conf）
	ConfigFile string // 系统配置文件路径

	InputDir  string // 输入数据目录（默认：inputs）
	InputFile string // 输入数据文件路径

	// ============================================
	// 任务编排（读写）
	// ============================================
	TaskFile string // 任务定义文件（Excel，包含配置+输入+结果）

	// ============================================
	// 应用程序管理的输出路径（读写）
	// ============================================
	OutputDir  string // 最终输出目录（默认：outputs）
	OutputFile string // 最终输出文件路径

	// WorkDir 自动创建在 OutputDir/.work/ 下，不对外暴露
}

// RegisterCommonFlags 注册通用参数
func RegisterCommonFlags() *CommonFlags {
	flags := &CommonFlags{}

	// 用户控制的输入
	flag.StringVar(&flags.ConfigDir, "config-dir", "config", "System configuration directory (user-provided, read-only)")
	flag.StringVar(&flags.ConfigFile, "config-file", "", "System configuration file path")

	flag.StringVar(&flags.InputDir, "input-dir", "input", "Input data directory (user-provided, read-only)")
	flag.StringVar(&flags.InputFile, "input-file", "", "Input data file path")

	// 任务编排
	flag.StringVar(&flags.TaskFile, "task-file", "", "Task definition file (Excel with config + inputs + results)")

	// 应用程序管理的输出
	flag.StringVar(&flags.OutputDir, "output-dir", "output", "Output directory (app-managed, work files will be in .work/ subdirectory)")
	flag.StringVar(&flags.OutputFile, "output-file", "", "Output file path")

	return flags
}

// ResolveOptions 路径解析选项
type ResolveOptions struct {
	DefaultOutputExt string // 默认输出文件扩展名（如 ".xlsx", ".csv"）
}

// ResolvedPaths 解析后的绝对路径
type ResolvedPaths struct {
	ConfigDir  string
	ConfigFile string
	InputDir   string
	InputFile  string
	TaskFile   string // 任务定义文件
	OutputDir  string
	OutputFile string
	WorkDir    string // 自动位于 OutputDir/.work/
}

// Resolve 解析所有路径（使用默认选项）
func (f *CommonFlags) Resolve() (*ResolvedPaths, error) {
	return f.ResolveWithOptions(ResolveOptions{DefaultOutputExt: ""})
}

// ResolveWithOptions 解析所有路径（自定义选项）
func (f *CommonFlags) ResolveWithOptions(opts ResolveOptions) (*ResolvedPaths, error) {
	// 1. 确定基础目录
	baseDir, err := determineBaseDir()
	if err != nil {
		return nil, err
	}

	// 2. 创建主 resolver
	appResolver, err := NewPathResolver(baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create app resolver: %w", err)
	}

	paths := &ResolvedPaths{}

	// 3. 解析目录
	if err := f.resolveDirs(appResolver, paths); err != nil {
		return nil, err
	}

	// 4. 解析文件
	if err := f.resolveFiles(paths, baseDir, opts); err != nil {
		return nil, err
	}

	return paths, nil
}

// resolveDirs 解析所有目录路径
func (f *CommonFlags) resolveDirs(appResolver *PathResolver, paths *ResolvedPaths) error {
	var err error

	// ============================================
	// 1. OutputDir（自动创建）
	// ============================================
	if f.OutputDir == "" {
		f.OutputDir = "outputs"
	}
	paths.OutputDir, err = appResolver.ResolveDirPath(f.OutputDir, createDir)
	if err != nil {
		return fmt.Errorf("failed to resolve output-dir: %w", err)
	}

	// ============================================
	// 2. WorkDir（固定为 OutputDir/.work/）
	// ============================================
	paths.WorkDir = filepath.Join(paths.OutputDir, DefaultWorkDirName)
	if err := os.MkdirAll(paths.WorkDir, 0755); err != nil {
		return fmt.Errorf("failed to create work-dir: %w", err)
	}

	// ============================================
	// 3. InputDir（不自动创建）
	// ============================================
	if f.InputDir != "" {
		paths.InputDir, err = appResolver.ResolveDirPath(f.InputDir, skipCreate)
		if err != nil {
			return fmt.Errorf("failed to resolve input-dir: %w", err)
		}
	}

	// ============================================
	// 4. ConfigDir（不自动创建）
	// ============================================
	if f.ConfigDir != "" {
		paths.ConfigDir, err = appResolver.ResolveDirPath(f.ConfigDir, skipCreate)
		if err != nil {
			return fmt.Errorf("failed to resolve config-dir: %w", err)
		}
	}

	return nil
}

// resolveFiles 解析所有文件路径
func (f *CommonFlags) resolveFiles(paths *ResolvedPaths, baseDir string, opts ResolveOptions) error {
	var err error

	// ============================================
	// 1. TaskFile（优先当前目录，可以不存在）
	// ============================================
	if f.TaskFile != "" {
		paths.TaskFile, err = resolveFileWithFallback(
			f.TaskFile,
			"", // 不使用特定目录
			baseDir,
			false, // 可以不存在（首次运行时会创建）
		)
		if err != nil {
			return fmt.Errorf("failed to resolve task-file: %w", err)
		}
	}

	// ============================================
	// 2. InputFile（优先 InputDir，回退 baseDir）
	// ============================================
	if f.InputFile != "" {
		paths.InputFile, err = resolveFileWithFallback(
			f.InputFile,
			paths.InputDir,
			baseDir,
			false, // 可以不存在
		)
		if err != nil {
			return fmt.Errorf("failed to resolve input-file: %w", err)
		}
	}

	// ============================================
	// 3. ConfigFile（优先 ConfigDir，回退 baseDir）
	// ============================================
	if f.ConfigFile != "" {
		paths.ConfigFile, err = resolveFileWithFallback(
			f.ConfigFile,
			paths.ConfigDir,
			baseDir,
			false, // 可以不存在
		)
		if err != nil {
			return fmt.Errorf("failed to resolve config-file: %w", err)
		}
	}

	// ============================================
	// 4. OutputFile（特殊处理：支持自动扩展名）
	// ============================================
	outputBaseDir := paths.OutputDir
	if outputBaseDir == "" {
		outputBaseDir = baseDir
	}

	outputResolver, err := NewPathResolver(outputBaseDir)
	if err != nil {
		return fmt.Errorf("failed to create output resolver: %w", err)
	}

	paths.OutputFile, err = outputResolver.ResolveOutputPath(
		f.OutputFile,
		f.OutputDir,
		opts.DefaultOutputExt,
	)
	if err != nil {
		return fmt.Errorf("failed to resolve output-file: %w", err)
	}

	// 从 OutputFile 反推 OutputDir（仅当用户未指定 OutputDir 时）
	if paths.OutputFile != "" && paths.OutputDir == "" {
		paths.OutputDir = filepath.Dir(paths.OutputFile)
	}

	return nil
}

// ============================================
// 包级函数（不依赖 CommonFlags 状态）
// ============================================

// determineBaseDir 确定基础目录
//
// 逻辑：
//   - 生产环境：使用可执行文件所在目录
//   - 开发环境：使用当前工作目录
func determineBaseDir() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}

	baseDir := filepath.Dir(exePath)

	// 开发环境检测：使用当前工作目录
	if isDevEnvironment(exePath) {
		if wd, err := os.Getwd(); err == nil {
			baseDir = wd
		}
	}

	return baseDir, nil
}

// isDevEnvironment 检测是否为开发环境
// isDevEnvironment 检测是否为开发环境
func isDevEnvironment(exePath string) bool {
	// 开发环境特征：可执行文件在临时构建目录
	return strings.Contains(filepath.ToSlash(exePath), "go-build")
}

// resolveFileWithFallback 解析文件路径（支持目录回退和存在性检查）
func resolveFileWithFallback(
	filePath string,
	primaryDir, fallbackDir string,
	checkExists bool,
) (string, error) {
	// 确定基础目录
	baseDir := primaryDir
	if baseDir == "" {
		baseDir = fallbackDir
	}

	// 创建 resolver
	resolver, err := NewPathResolver(baseDir)
	if err != nil {
		return "", fmt.Errorf("failed to create resolver for %s: %w", baseDir, err)
	}

	// 解析路径
	resolved, err := resolver.ResolveFilePath(filePath, baseDir)
	if err != nil {
		return "", err
	}

	// 检查文件是否存在（如果需要）
	if checkExists {
		if err := resolver.EnsureFileExists(resolved); err != nil {
			return "", err
		}
	}

	return resolved, nil
}

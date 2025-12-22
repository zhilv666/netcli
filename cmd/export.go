package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"netcli/config"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "导出默认配置文件",
	Long:  "可以将默认配置导出为 YAML, TOML, JSON 格式文件，支持自定义路径和格式, 生效顺序: YAML, TOML, JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 获取参数
		filePath, _ := cmd.Flags().GetString("file")
		format, _ := cmd.Flags().GetString("format")

		// 默认文件路径和格式
		if filePath == "" {
			// 获取用户的 Home 目录
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("获取用户主目录失败: %w", err)
			}
			// 默认导出到 Home 目录下的 myapp_config.yaml
			filePath = filepath.Join(homeDir, "netctl", "config.yaml")
		}
		if format == "" {
			format = "yaml"
		}

		format = strings.ToLower(format)
		if format != "yaml" && format != "yml" && format != "toml" && format != "json" {
			return fmt.Errorf("不支持的格式: %s, 可选: yaml, toml, json", format)
		}

		// 根据格式修改文件后缀
		ext := strings.ToLower(filepath.Ext(filePath))
		if ext == "" || ext != "."+format {
			filePath = strings.TrimSuffix(filePath, ext) + "." + format
		}

		// 确保目录存在
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return fmt.Errorf("无法创建目录: %w", err)
		}

		// 获取默认配置
		defaultConfig := config.DefaultConfig()

		// 检查文件是否存在并提示覆盖
		if _, err := os.Stat(filePath); err == nil {
			overwrite, _ := cmd.Flags().GetBool("overwrite")
			if !overwrite {
				return fmt.Errorf("文件 %s 已存在，使用 --overwrite 强制覆盖", filePath)
			}
		}

		// 创建文件
		f, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("创建文件失败: %w", err)
		}
		defer f.Close()

		// 写入不同格式
		switch format {
		case "yaml", "yml":
			enc := yaml.NewEncoder(f)
			defer enc.Close()
			if err := enc.Encode(defaultConfig); err != nil {
				return fmt.Errorf("YAML 编码失败: %w", err)
			}
		case "json":
			enc := json.NewEncoder(f)
			enc.SetIndent("", "  ")
			if err := enc.Encode(defaultConfig); err != nil {
				return fmt.Errorf("JSON 编码失败: %w", err)
			}
		case "toml":
			data, err := toml.Marshal(defaultConfig)
			if err != nil {
				return fmt.Errorf("TOML 编码失败: %w", err)
			}
			if _, err := f.Write(data); err != nil {
				return fmt.Errorf("写入 TOML 文件失败: %w", err)
			}
		}

		absPath, err := filepath.Abs(filePath)
		if err != nil {
			return fmt.Errorf("获取绝对路径失败: %w", err)
		}
		fmt.Printf("默认配置已导出到: %s\n", absPath)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringP("file", "f", "", "导出文件路径 (默认导出到用户 Home 目录下 netctl/config.yaml)")
	exportCmd.Flags().StringP("format", "t", "yaml", "导出格式: yaml, toml, json (默认 yaml)")
	exportCmd.Flags().BoolP("overwrite", "o", false, "强制覆盖已存在的文件")

	rootCmd.AddCommand(exportCmd)
}

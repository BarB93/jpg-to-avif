package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Config struct {
	InputDir  string
	OutputDir string
	Quality   int
	Recursive bool
	Overwrite bool
}

func main() {
	config := Config{}

	flag.StringVar(&config.InputDir, "in", "./images", "Папка с JPG/JPEG файлами")
	flag.StringVar(&config.OutputDir, "out", "", "Папка для AVIF файлов. Если пусто, используется input")
	flag.IntVar(&config.Quality, "quality", 70, "Качество AVIF от 1 до 100")
	flag.BoolVar(&config.Recursive, "recursive", false, "Искать JPG/JPEG рекурсивно во вложенных папках")
	flag.BoolVar(&config.Overwrite, "overwrite", false, "Перезаписывать существующие AVIF файлы")

	flag.Parse()

	if config.OutputDir == "" {
		config.OutputDir = config.InputDir
	}

	if err := validateConfig(config); err != nil {
		fmt.Println("Ошибка:", err)
		os.Exit(1)
	}

	imageMagickCommand, err := findImageMagickCommand()
	if err != nil {
		fmt.Println("Ошибка:", err)
		fmt.Println("ImageMagick установлен, но команда convert/magick не найдена в PATH")
		os.Exit(1)
	}

	fmt.Println("Используется ImageMagick команда:", imageMagickCommand)

	convertedCount, skippedCount, err := convertFolder(config, imageMagickCommand)
	if err != nil {
		fmt.Println("Ошибка конвертации:", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("Готово.")
	fmt.Println("Сконвертировано:", convertedCount)
	fmt.Println("Пропущено:", skippedCount)
}

func validateConfig(config Config) error {
	if config.Quality < 1 || config.Quality > 100 {
		return fmt.Errorf("quality должен быть от 1 до 100")
	}

	inputInfo, err := os.Stat(config.InputDir)
	if err != nil {
		return fmt.Errorf("папка input недоступна: %w", err)
	}

	if !inputInfo.IsDir() {
		return fmt.Errorf("input не является папкой: %s", config.InputDir)
	}

	if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
		return fmt.Errorf("не удалось создать output папку: %w", err)
	}

	return nil
}

func findImageMagickCommand() (string, error) {
	if magickPath, err := exec.LookPath("magick"); err == nil {
		return magickPath, nil
	}

	if convertPath, err := exec.LookPath("convert"); err == nil {
		return convertPath, nil
	}

	return "", fmt.Errorf("не найдена команда magick или convert")
}

func convertFolder(config Config, imageMagickCommand string) (int, int, error) {
	convertedCount := 0
	skippedCount := 0

	walkFn := func(inputPath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			if !config.Recursive && inputPath != config.InputDir {
				return filepath.SkipDir
			}

			return nil
		}

		if !isJpg(inputPath) {
			return nil
		}

		outputPath, err := getOutputPath(config, inputPath)
		if err != nil {
			return err
		}

		if !config.Overwrite && fileExists(outputPath) {
			fmt.Println("Пропущено, уже существует:", outputPath)
			skippedCount++
			return nil
		}

		if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
			return fmt.Errorf("не удалось создать папку для %s: %w", outputPath, err)
		}

		fmt.Printf("Конвертация: %s -> %s\n", inputPath, outputPath)

		if err := convertJpgToAvif(imageMagickCommand, inputPath, outputPath, config.Quality); err != nil {
			return fmt.Errorf("ошибка файла %s: %w", inputPath, err)
		}

		convertedCount++

		return nil
	}

	err := filepath.Walk(config.InputDir, walkFn)

	return convertedCount, skippedCount, err
}

func isJpg(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))

	return ext == ".jpg" || ext == ".jpeg"
}

func getOutputPath(config Config, inputPath string) (string, error) {
	relativePath, err := filepath.Rel(config.InputDir, inputPath)
	if err != nil {
		return "", err
	}

	ext := filepath.Ext(relativePath)
	relativePathWithoutExt := strings.TrimSuffix(relativePath, ext)

	return filepath.Join(config.OutputDir, relativePathWithoutExt+".avif"), nil
}

func fileExists(filePath string) bool {
	_, err := os.Stat(filePath)

	return err == nil
}

func convertJpgToAvif(imageMagickCommand string, inputPath string, outputPath string, quality int) error {
	cmd := exec.Command(
		imageMagickCommand,
		inputPath,
		"-quality",
		fmt.Sprintf("%d", quality),
		outputPath,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

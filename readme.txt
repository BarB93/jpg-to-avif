# Обычный запуск: конвертирует JPG/JPEG в AVIF в этой же папке
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/

# Обычный запуск с качеством 80
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -quality 80

# Обычный запуск с перезаписью уже существующих AVIF файлов
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -overwrite

# Обычный запуск с качеством 80 и перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -quality 80 -overwrite

# Конвертация в отдельную папку
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/

# Конвертация в отдельную папку с качеством 80
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -quality 80

# Конвертация в отдельную папку с перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -overwrite

# Конвертация в отдельную папку с качеством 80 и перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -quality 80 -overwrite

# Рекурсивная конвертация: включая вложенные папки
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -recursive

# Рекурсивная конвертация с качеством 80
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -recursive -quality 80

# Рекурсивная конвертация с перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -recursive -overwrite

# Рекурсивная конвертация с качеством 80 и перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -recursive -quality 80 -overwrite

# Рекурсивная конвертация в отдельную папку
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -recursive

# Рекурсивная конвертация в отдельную папку с качеством 80
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -recursive -quality 80

# Рекурсивная конвертация в отдельную папку с перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -recursive -overwrite

# Рекурсивная конвертация в отдельную папку с качеством 80 и перезаписью
go run jpg-to-avif.go -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -recursive -quality 80 -overwrite

# Сборка скрипта в бинарник
go build -o jpg-to-avif jpg-to-avif.go

# Запуск собранного бинарника: обычная конвертация в этой же папке
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/

# Запуск собранного бинарника с качеством 80
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -quality 80

# Запуск собранного бинарника с перезаписью
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -overwrite

# Запуск собранного бинарника с качеством 80 и перезаписью
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -quality 80 -overwrite

# Запуск собранного бинарника с выводом в отдельную папку
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/

# Запуск собранного бинарника с выводом в отдельную папку и качеством 80
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -quality 80

# Запуск собранного бинарника с выводом в отдельную папку, качеством 80 и перезаписью
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -quality 80 -overwrite

# Запуск собранного бинарника рекурсивно, в отдельную папку, с качеством 80 и перезаписью
./jpg-to-avif -in ../thestory-abkhazia/public/trails/musera/ -out ../thestory-abkhazia/public/trails/musera-avif/ -recursive -quality 80 -overwrite

package mime

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/os"
)

func _mimeGlobs() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("/usr/local/share/mime/globs2"), moxierun.Lit("/usr/share/mime/globs2")}
}

func _typeFiles() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("/etc/mime.types"), moxierun.Lit("/etc/apache2/mime.types"), moxierun.Lit("/etc/apache/mime.types"), moxierun.Lit("/etc/httpd/conf/mime.types"), moxierun.Lit("/usr/local/etc/mime.types"), moxierun.Lit("/usr/share/misc/mime.types")}
}

func loadMimeGlobsFile(filename []byte, m *mimeTypesStore) (rerr error) {
	f, err := os.Open(filename)
	_ = f
	_ = err
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	_ = scanner
	for scanner.Scan() {

		fields := bytes.Split([]byte(scanner.Text()), moxierun.Lit(":"))
		_ = fields
		if int32(len(fields)) < 3 || int32(len(fields[0])) < 1 || int32(len(fields[2])) < 3 {
			continue
		} else if fields[0][0] == '#' || fields[2][0] != '*' || fields[2][1] != '.' {
			continue
		}
		extension := moxierun.Reslice(fields[2], int32(1), int32(len(fields[2])))
		_ = extension
		if bytes.ContainsAny(extension, moxierun.Lit("?*[")) {

			continue
		}
		if _, ok := m.types[string(extension)]; ok {

			continue
		}
		m.setExtensionType(extension, fields[1])
	}
	if serr := scanner.Err(); serr != nil {
		moxierun.Fatal(serr.Error())
	}
	return nil
}

func loadMimeFile(filename []byte, m *mimeTypesStore) {
	f, err := os.Open(filename)
	_ = f
	_ = err
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	_ = scanner
	for scanner.Scan() {
		fields := bytes.Fields([]byte(scanner.Text()))
		_ = fields
		if int32(len(fields)) <= 1 || fields[0][0] == '#' {
			continue
		}
		mimeType := fields[0]
		_ = mimeType
		for _, ext := range moxierun.Reslice(fields, int32(1), int32(len(fields))) {
			_ = ext
			if ext[0] == '#' {
				break
			}
			m.setExtensionType(moxierun.Concat(moxierun.Lit("."), []byte(ext)), mimeType)
		}
	}
	if serr := scanner.Err(); serr != nil {
		moxierun.Fatal(serr.Error())
	}
}

func osInitMime(m *mimeTypesStore) {
	for _, filename := range _mimeGlobs() {
		_ = filename
		if err := loadMimeGlobsFile(filename, m); err == nil {
			return
		}
	}

	for _, filename := range _typeFiles() {
		_ = filename
		loadMimeFile(filename, m)
	}
}

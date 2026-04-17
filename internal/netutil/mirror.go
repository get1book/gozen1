package netutil

import (
	"net/url"
	"path"
	"strings"
)

// ParseMirrorURLs 解析镜像URL，自动拼接路径
// 如果镜像只包含域名（如 http://mirror1.com/），自动从主URL提取路径拼接
func ParseMirrorURLs(primaryURL string, mirrors string) []string {
	if mirrors == "" {
		return nil
	}

	// 解析主URL，提取路径部分
	primary, err := url.Parse(primaryURL)
	if err != nil {
		// 如果解析失败，直接按逗号分割返回
		return strings.Split(mirrors, ",")
	}

	// 提取主URL的文件路径（去掉开头的/）
	pathPart := strings.TrimPrefix(primary.Path, "/")

	var result []string
	for _, mirror := range strings.Split(mirrors, ",") {
		mirror = strings.TrimSpace(mirror)
		if mirror == "" {
			continue
		}

		// 解析镜像URL
		mirrorParsed, err := url.Parse(mirror)
		if err != nil {
			// 解析失败，直接使用
			result = append(result, mirror)
			continue
		}

		// 如果镜像URL没有路径或只有根路径，拼接主URL的路径
		if mirrorParsed.Path == "" || mirrorParsed.Path == "/" {
			mirrorParsed.Path = path.Join("/", pathPart)
			result = append(result, mirrorParsed.String())
		} else {
			// 确保路径以/结尾，然后拼接完整文件路径
			if !strings.HasSuffix(mirrorParsed.Path, "/") {
				mirrorParsed.Path += "/"
			}
			// 检查路径是否已经包含主URL的路径部分
			// 使用 HasSuffix 而非 Contains 避免误判（如 /mirror/file.tar.gz/other）
			if strings.HasSuffix(mirrorParsed.Path, primary.Path) || 
			   strings.HasSuffix(mirrorParsed.Path, primary.Path+"/") {
				result = append(result, mirror)
			} else {
				mirrorParsed.Path = path.Join(mirrorParsed.Path, pathPart)
				result = append(result, mirrorParsed.String())
			}
		}
	}

	return result
}

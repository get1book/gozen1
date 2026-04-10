package netutil

import (
	"testing"
)

func TestParseMirrorURLs_EmptyMirrors(t *testing.T) {
	result := ParseMirrorURLs("http://example.com/file.zip", "")
	if result != nil {
		t.Errorf("空镜像列表应返回 nil, 得到 %v", result)
	}
}

func TestParseMirrorURLs_OnlyDomain(t *testing.T) {
	primary := "http://example.com/path/to/file.zip"
	mirrors := "http://mirror1.com/,http://mirror2.com/"

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 2 {
		t.Fatalf("期望 2 个镜像 URL, 得到 %d", len(result))
	}

	expected1 := "http://mirror1.com/path/to/file.zip"
	expected2 := "http://mirror2.com/path/to/file.zip"

	if result[0] != expected1 {
		t.Errorf("镜像 1: 期望 %q, 得到 %q", expected1, result[0])
	}
	if result[1] != expected2 {
		t.Errorf("镜像 2: 期望 %q, 得到 %q", expected2, result[1])
	}
}

func TestParseMirrorURLs_FullPath(t *testing.T) {
	primary := "http://example.com/path/to/file.zip"
	mirrors := "http://mirror1.com/path/to/file.zip"

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 1 {
		t.Fatalf("期望 1 个镜像 URL, 得到 %d", len(result))
	}

	if result[0] != mirrors {
		t.Errorf("期望 %q, 得到 %q", mirrors, result[0])
	}
}

func TestParseMirrorURLs_PartialPath(t *testing.T) {
	primary := "http://example.com/path/to/file.zip"
	mirrors := "http://mirror1.com/path/"

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 1 {
		t.Fatalf("期望 1 个镜像 URL, 得到 %d", len(result))
	}

	expected := "http://mirror1.com/path/path/to/file.zip"
	if result[0] != expected {
		t.Errorf("期望 %q, 得到 %q", expected, result[0])
	}
}

func TestParseMirrorURLs_InvalidPrimaryURL(t *testing.T) {
	primary := "not a valid url"
	mirrors := "http://mirror1.com/"

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 1 {
		t.Fatalf("期望 1 个镜像 URL, 得到 %d", len(result))
	}

	// 主 URL 无效时，直接返回分割后的镜像列表并拼接路径
	expected := "http://mirror1.com/not%20a%20valid%20url"
	if result[0] != expected {
		t.Errorf("期望 %q, 得到 %q", expected, result[0])
	}
}

func TestParseMirrorURLs_InvalidMirrorURL(t *testing.T) {
	primary := "http://example.com/file.zip"
	mirrors := "invalid mirror,http://valid.com/"

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 2 {
		t.Fatalf("期望 2 个镜像 URL, 得到 %d", len(result))
	}

	// 无效的镜像 URL 会被解析失败，然后拼接路径
	expected := "invalid%20mirror/file.zip"
	if result[0] != expected {
		t.Errorf("无效的镜像应原样返回：期望 %q, 得到 %q", expected, result[0])
	}
}

func TestParseMirrorURLs_WithWhitespace(t *testing.T) {
	primary := "http://example.com/file.zip"
	mirrors := "  http://mirror1.com/  ,  http://mirror2.com/  "

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 2 {
		t.Fatalf("期望 2 个镜像 URL, 得到 %d", len(result))
	}

	expected1 := "http://mirror1.com/file.zip"
	expected2 := "http://mirror2.com/file.zip"

	if result[0] != expected1 {
		t.Errorf("镜像 1: 期望 %q, 得到 %q", expected1, result[0])
	}
	if result[1] != expected2 {
		t.Errorf("镜像 2: 期望 %q, 得到 %q", expected2, result[1])
	}
}

func TestParseMirrorURLs_EmptyMirrorEntry(t *testing.T) {
	primary := "http://example.com/file.zip"
	mirrors := "http://mirror1.com/,,http://mirror2.com/"

	result := ParseMirrorURLs(primary, mirrors)
	if len(result) != 2 {
		t.Fatalf("期望 2 个镜像 URL (跳过空条目), 得到 %d", len(result))
	}
}

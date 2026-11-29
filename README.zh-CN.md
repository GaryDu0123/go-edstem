# go-edstem

[English](README.md) · 简体中文

适用于 Go 1.22 及以上版本的非官方 Ed SDK。包名为 `edstem`，仅依赖 Go 标准库。

## 快速开始

在使用 SDK 的 Go 项目目录中运行以下命令，从私有 GitHub 仓库安装。请使用有仓库读取权限的 Git 凭据。

```powershell
$env:GOPRIVATE = 'github.com/GaryDu0123/go-edstem'
go get 'github.com/GaryDu0123/go-edstem@master'
```

运行示例前设置环境变量 `ED_API_TOKEN`。默认 API 地址为 `https://us.edstem.org/api`。其他地区可将 Ed 账户 API Tokens 页面列出的服务器地址填入 `Config.BaseURL`。

以下示例打印已加入的课程，并列出每门课讨论区第一页中的公告。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/GaryDu0123/go-edstem"
)

func main() {
	client, err := edstem.NewClient(os.Getenv("ED_API_TOKEN"), nil)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	account, err := client.Me(ctx)
	if err != nil {
		log.Fatal(err)
	}

	for _, enrollment := range account.Courses {
		course := enrollment.Course
		fmt.Println(course.Code, course.Name)

		threads, err := client.ListThreads(ctx, course.ID, edstem.ThreadListOptions{
			Limit: 30,
			Sort:  "new",
		})
		if err != nil {
			log.Fatal(err)
		}
		for _, thread := range threads {
			if thread.Type == "announcement" {
				fmt.Println(thread.ID, thread.Title, thread.CreatedAt)
			}
		}
	}
}
```

## API 参考

### 账号与课程

| 方法 | 用途 |
| --- | --- |
| `Me` | 读取当前用户、加入的课程和课程角色。 |

### 用户活动

| 方法 | 用途 |
| --- | --- |
| `ListUserActivity` | 按用户 ID 分页读取帖子、回答和评论，支持按课程与活动类型筛选，每页最多 50 条。通过 `Value.Type` 区分回答和评论。 |

### 读取讨论帖

| 方法 | 用途 |
| --- | --- |
| `ListThreads` | 通过 `Limit`、`Offset` 和 `Sort` 分页读取课程帖子。下一页的偏移量增加本页实际返回的条数，遇到空页结束。 |
| `GetThread` | 按全局帖子 ID 读取帖子、回答和嵌套评论。 |
| `GetThreadByNumber` | 按课程 ID 和页面显示的 `#编号` 读取帖子、回答和嵌套评论。 |
| `GetThreadDetails` | 按全局帖子 ID 读取帖子及参与者资料。 |
| `GetThreadDetailsByNumber` | 按课程 ID 和页面显示的 `#编号` 读取帖子及参与者资料。 |

### 创建与编辑讨论帖

| 方法 | 用途 |
| --- | --- |
| `CreateThread` | 在课程中创建帖子，正文使用 Ed XML。 |
| `UpdateThread` | 按全局 ID 编辑帖子。补丁只发送非 `nil` 字段，包括指向 `false` 或空字符串的字段。 |

Ed XML 正文示例

```xml
<document version="2.0"><paragraph>Hello</paragraph></document>
```

### 讨论帖操作

| 方法 | 用途 |
| --- | --- |
| `SetThreadLocked` | 按全局帖子 ID 锁定或解锁。 |
| `SetThreadPinned` | 按全局帖子 ID 置顶或取消置顶。 |
| `SetThreadEndorsed` | 按全局帖子 ID 认可或撤销认可。 |
| `SetThreadStarred` | 按全局帖子 ID 为当前用户添加或移除星标。 |

### 课节（实验性）

| 方法 | 用途 |
| --- | --- |
| `ListLessons` | 读取课程的课节列表。 |
| `GetLesson` | 读取课节详情和可用的幻灯片元数据。服务器未提供截止时间时，`DueAt` 为 `nil`。 |

### 文件

| 方法 | 用途 |
| --- | --- |
| `UploadFile` | 传入文件名、MIME 类型和 `io.Reader` 上传文件。SDK 会在内存中缓冲文件。 |
| `UploadFileFromURL` | 由 Ed 从 HTTP 或 HTTPS URL 导入文件并返回文件元数据。 |

## 客户端行为

每个方法都接收 `context.Context`。默认 HTTP 超时为 30 秒，可通过 `Config.HTTPClient` 自定义传输和超时。

非 2xx 响应返回 `*edstem.APIError`，可通过 `errors.As` 读取 `StatusCode`、`Body` 和 `RetryAfter`。写操作需要由调用方决定是否重试。时间保留 Ed 返回的时区偏移。讨论帖的 `CreatedAt` 表示发帖时间，课节的 `DueAt` 表示截止时间。

## 真实账号测试

在 SDK 项目目录中设置 `ED_API_TOKEN`，然后运行下列命令。程序默认访问美国服务器，可通过 `ED_API_BASE_URL` 指定其他地区的 API 地址。

```powershell
go run ./cmd/edstem-smoke
go run ./cmd/edstem-smoke -course 12345 -limit 5
go run ./cmd/edstem-smoke -course 12345 -lessons
```

第一条命令列出你已加入的课程。把后两条命令中的 `12345` 换成实际的课程 ID。运行 `go run ./cmd/edstem-smoke -h` 可查看读取指定帖子、课节详情和个人活动的参数。程序只发起读取请求。

## 测试

运行 `go test ./...` 和 `go vet ./...`。测试使用模拟 HTTP 响应。接口可用性取决于 Ed 部署版本、课程功能和账号权限。

## 参考资料

- [edapi HTTP documentation](https://github.com/smartspot2/edapi/blob/master/docs/api_docs.md)
- [edstem Rust client](https://docs.rs/edstem/latest/edstem/)
- [hschafer/edstem](https://github.com/hschafer/edstem)
- [edapi-fork](https://pypi.org/project/edapi-fork/)
- [edstem-api](https://pypi.org/project/edstem-api/)

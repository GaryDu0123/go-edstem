# go-edstem

[English](README.md) · 简体中文

适用于 Go 1.22 及以上版本的非官方 Ed API 客户端，仅依赖 Go 标准库。

## 安装

```sh
go get github.com/GaryDu0123/go-edstem
```

## 快速开始

将 `ED_API_TOKEN` 设为你的 Ed API token。以下示例列出你已加入的课程。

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

	account, err := client.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, enrollment := range account.Courses {
		fmt.Println(enrollment.Course.ID, enrollment.Course.Code, enrollment.Course.Name)
	}
}
```

默认 API 地址为 `https://us.edstem.org/api`。使用其他地区时，将 Ed API Tokens 页面显示的服务器地址填入 `edstem.Config.BaseURL`。

## API 参考

`ctx` 是 `context.Context`。帖子状态操作传 `true` 启用，传 `false` 取消。

### 账号与课程

| 调用示例 | 用途 |
| --- | --- |
| `client.Me(ctx)` | 读取当前用户、加入的课程和课程角色。 |

### 用户活动

| 调用示例 | 用途 |
| --- | --- |
| `client.ListUserActivity(ctx, userID, edstem.UserActivityOptions{Limit: 20})` | 按用户 ID 分页读取帖子、回答和评论，支持按课程与活动类型筛选，每页最多 50 条。通过 `Value.Type` 区分回答和评论。 |

### 读取讨论帖

| 调用示例 | 用途 |
| --- | --- |
| `client.ListThreads(ctx, courseID, edstem.ThreadListOptions{Limit: 20, Sort: "new"})` | 通过 `Limit`、`Offset` 和 `Sort` 分页读取课程帖子。下一页的偏移量增加本页实际返回的条数，遇到空页结束。 |
| `client.GetThread(ctx, threadID)` | 按全局帖子 ID 读取帖子、回答和嵌套评论。 |
| `client.GetThreadByNumber(ctx, courseID, number)` | 按课程 ID 和页面显示的 `#编号` 读取帖子、回答和嵌套评论。 |
| `client.GetThreadDetails(ctx, threadID)` | 按全局帖子 ID 读取帖子及参与者资料。 |
| `client.GetThreadDetailsByNumber(ctx, courseID, number)` | 按课程 ID 和页面显示的 `#编号` 读取帖子及参与者资料。 |

### 创建与编辑讨论帖

| 调用示例 | 用途 |
| --- | --- |
| `client.CreateThread(ctx, courseID, input)` | 在课程中创建帖子，正文使用 Ed XML。 |
| `client.UpdateThread(ctx, threadID, patch)` | 按全局 ID 编辑帖子。补丁只发送非 `nil` 字段，包括指向 `false` 或空字符串的字段。 |

`input` 使用 `edstem.NewThread`，`patch` 使用 `edstem.ThreadPatch`。`Content` 字段采用 Ed XML 格式。

```xml
<document version="2.0"><paragraph>Hello</paragraph></document>
```

### 讨论帖操作

| 调用示例 | 用途 |
| --- | --- |
| `client.SetThreadLocked(ctx, threadID, true)` | 按全局帖子 ID 锁定或解锁。 |
| `client.SetThreadPinned(ctx, threadID, true)` | 按全局帖子 ID 置顶或取消置顶。 |
| `client.SetThreadEndorsed(ctx, threadID, true)` | 按全局帖子 ID 认可或撤销认可。 |
| `client.SetThreadStarred(ctx, threadID, true)` | 按全局帖子 ID 为当前用户添加或移除星标。 |

### 课节（实验性）

| 调用示例 | 用途 |
| --- | --- |
| `client.ListLessons(ctx, courseID)` | 读取课程的课节列表，包含当前用户的进度：`Kind`（`content` 或 `attempt`）、`Status`（`unattempted`、`attempted` 或 `completed`）、`SubmittedAt`、可见性标志，以及课程统一日期和 `Effective*` 日期（后者包含该用户的个别调整，例如延期）。 |
| `client.ListLessonsWithModules(ctx, courseID)` | 与 `ListLessons` 相同，同时返回课程的课节模块（`ID`、`Name`），每个课节的 `ModuleID` 指向其中一个模块。 |
| `client.GetLesson(ctx, lessonID)` | 读取课节详情和可用的幻灯片元数据。服务器未提供截止时间时，`DueAt` 为 `nil`。 |

### 文件

| 调用示例 | 用途 |
| --- | --- |
| `client.UploadFile(ctx, filename, mediaType, reader)` | 传入文件名、MIME 类型和 `io.Reader` 上传文件。SDK 会在内存中缓冲文件。 |
| `client.UploadFileFromURL(ctx, sourceURL)` | 由 Ed 从 HTTP 或 HTTPS URL 导入文件并返回文件元数据。 |

运行 `go test ./...` 可用模拟 HTTP 响应测试。


## 参考资料

- [edapi HTTP documentation](https://github.com/smartspot2/edapi/blob/master/docs/api_docs.md)
- [edstem Rust client](https://docs.rs/edstem/latest/edstem/)
- [hschafer/edstem](https://github.com/hschafer/edstem)
- [edapi-fork](https://pypi.org/project/edapi-fork/)
- [edstem-api](https://pypi.org/project/edstem-api/)

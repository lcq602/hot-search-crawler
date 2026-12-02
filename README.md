# 热搜订阅中心 · Hot Search RSS

**把微博、抖音、小红书热榜变成可直接订阅的 RSS。**

本项目基于 Go 实现，定时抓取多个平台的公开热榜，统一整理为 JSON，并额外生成标准 **RSS 2.0 XML**。部署到 GitHub Pages 后，你可以在 Folo、Inoreader、Feedly 等 RSS 阅读器中添加订阅地址，集中查看热搜变化。

> 当前项目重点：多平台热榜采集 + RSS 订阅输出。RSS 是本项目生成的静态 XML 文件，不依赖 RSSHub 公共节点。

## RSS 订阅地址

部署完成后，使用以下地址订阅：

| 订阅源 | RSS 地址 |
| --- | --- |
| **微博热搜** | `https://lcq602.github.io/hot-search-crawler/weibo.xml` |
| 抖音热搜 | `https://lcq602.github.io/hot-search-crawler/douyin.xml` |
| 小红书热搜 | `https://lcq602.github.io/hot-search-crawler/xiaohongshu.xml` |
| 全平台汇总 | `https://lcq602.github.io/hot-search-crawler/rss.xml` |

**推荐先订阅微博热搜**。如果希望一个订阅源覆盖全部平台，再添加全平台汇总。

> 注意：以上是本仓库预期使用的 Pages 地址。首次使用前，必须先在仓库 Settings → Pages 将发布源设置为 **GitHub Actions**，并确保 `live` 工作流成功部署。若 Pages 尚未启用或部署失败，订阅地址会返回 404。

## 功能特性

- **多平台热榜**：支持微博、抖音、小红书，统一为相同的数据结构。
- **标准 RSS 2.0**：每条热搜生成一个 RSS Item，阅读器可直接解析。
- **独立订阅源**：每个平台各有一个 XML 文件，同时提供全平台汇总订阅。
- **热搜信息完整**：包含标题、原始跳转链接、平台、排名、热度和标签。
- **JSON 保留**：继续提供实时 JSON，方便程序或其他服务调用。
- **自动更新**：GitHub Actions 执行抓取并发布静态文件；实时工作流设计为每 10 分钟触发，另有 GitHub schedule 兜底。
- **历史归档**：保留原项目的小时快照、日报和 Markdown 热榜归档能力。
- **无需数据库**：抓取结果以 JSON、XML 文件形式输出，可通过 GitHub Pages 等静态托管服务发布。

## RSS 条目包含什么

每条热搜会成为一条 RSS Item：

- 标题：热搜关键词或话题
- 链接：跳转到对应平台的搜索/话题页面
- 描述：平台名称、榜单排名、热度和标签
- GUID：用于帮助 RSS 阅读器识别条目

RSS 使用本轮抓取快照的生成时间作为条目时间。热搜榜单是动态榜单，因此同一话题在不同轮次可能再次出现；阅读器如何合并或提示更新，取决于阅读器自身的 GUID 去重策略。

## 如何订阅

以 Folo 为例：

1. 先确认 GitHub Pages 已经成功部署。
2. 打开 Folo，选择添加订阅。
3. 粘贴上方的微博 RSS 地址：
   `https://lcq602.github.io/hot-search-crawler/weibo.xml`
4. 保存后即可在阅读器中查看微博热搜。

其他支持 RSS 2.0 的阅读器也可以使用相同地址。

## 在线数据

- 实时 JSON：[`latest.json`](https://lcq602.github.io/hot-search-crawler/latest.json)
- 微博 RSS：[`weibo.xml`](https://lcq602.github.io/hot-search-crawler/weibo.xml)
- 抖音 RSS：[`douyin.xml`](https://lcq602.github.io/hot-search-crawler/douyin.xml)
- 小红书 RSS：[`xiaohongshu.xml`](https://lcq602.github.io/hot-search-crawler/xiaohongshu.xml)
- 全平台 RSS：[`rss.xml`](https://lcq602.github.io/hot-search-crawler/rss.xml)

## GitHub Pages 部署

本仓库通过 `.github/workflows/live.yml` 构建并发布实时数据。

首次部署需要进行一次性配置：

1. 打开仓库 **Settings → Pages**。
2. 在 **Build and deployment → Source** 中选择 **GitHub Actions**。
3. 打开 **Settings → Actions → General**，确认 Actions 有运行工作流所需的权限。
4. 进入 **Actions → live**，选择 `master` 分支，点击 **Run workflow** 手动运行。
5. 等待工作流显示绿色成功状态，再访问 RSS 地址。

实时工作流会执行以下步骤：

1. 运行 Go 抓取程序，抓取微博、抖音、小红书热榜。
2. 将实时 JSON 和 RSS XML 写入 `dist/`。
3. 上传 `dist/` 为 Pages artifact。
4. 部署到 GitHub Pages。

RSS 文件由抓取程序在每轮实时抓取时生成，并与实时 JSON 一起发布。若工作流失败、所有平台抓取失败或 Pages 未完成初始化，RSS 文件可能暂时不可用。

## 本地运行

需要 Go（版本以仓库 `go.mod` 为准）。

```bash
git clone https://github.com/lcq602/hot-search-crawler.git
cd hot-search-crawler

# 抓取一次并更新今日 README 热榜
go run ./cmd/hot-search-crawler crawl --update-readme

# 只输出 JSON，不写入文件
go run ./cmd/hot-search-crawler crawl --dry-run

# 生成实时 JSON 与 RSS 文件到 dist 目录
go run ./cmd/hot-search-crawler crawl --live --data dist
```

执行实时模式后，`dist/` 中会生成：

```text
dist/
├── latest.json
├── weibo.xml
├── douyin.xml
├── xiaohongshu.xml
└── rss.xml
```

如果只想抓取部分平台：

```bash
go run ./cmd/hot-search-crawler crawl --live --sources weibo --data dist
```

## 数据结构

实时 JSON 的核心结构示例：

```json
{
  "schema_version": 1,
  "generated_at": "2026-12-02T10:00:00+08:00",
  "timezone": "Asia/Shanghai",
  "boards": [
    {
      "platform": "weibo",
      "name": "微博",
      "ok": true,
      "items": [
        {
          "rank": 1,
          "title": "示例热搜",
          "url": "https://s.weibo.com/weibo?q=示例热搜",
          "hot": 123456,
          "tag": "热"
        }
      ]
    }
  ]
}
```

每个平台的榜单状态独立记录。单个平台抓取失败不会抹掉其他平台的成功结果；若所有平台均抓取失败，本轮实时发布会失败，避免用空榜覆盖正常数据。

## 更新频率与限制

- 实时 RSS / JSON：工作流目标为每 10 分钟更新一次。
- GitHub Actions 的定时触发属于 best-effort，实际执行可能延迟；手动触发可用于验证或补跑。
- RSS 静态文件只有在新一轮抓取成功并完成 Pages 部署后才会更新。
- 各平台可能调整接口、请求策略或风控规则，抓取成功率和更新频率不作永久保证。
- 微博等平台可能对自动化访问进行限制；本项目不承诺绕过验证码或平台风控。

## 项目结构

```text
cmd/hot-search-crawler/   # 命令行入口
internal/crawl/           # 抓取调度与快照模型
internal/source/          # 微博、抖音、小红书数据源
internal/rss/             # RSS 2.0 XML 生成
internal/store/           # JSON 快照与历史归档
.github/workflows/        # GitHub Actions 工作流
deploy/                   # 自动触发相关部署配置
docs/                     # 使用与部署文档
```

## 免责声明

本项目仅用于学习、个人信息整理和技术研究。热榜数据及相关内容归各平台和原作者所有。使用者应遵守相关平台服务条款、访问规则及适用法律法规，合理控制请求频率，不得将项目用于侵犯他人权益或干扰平台正常服务的用途。

## License

本项目沿用上游项目的 MIT License，详见 [LICENSE](LICENSE)。

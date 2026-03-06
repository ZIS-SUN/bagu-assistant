# 八股背诵学习助手

个人技术面试八股文背诵学习工具，支持闪卡、默写、口述、模拟面试、费曼学习法五种学习模式，集成 AI 助手进行智能批改和对话。

**现已支持桌面应用 (Windows / macOS / Linux)，双击即用，无需安装数据库。**

## 技术栈

- **前端**: Vue 3 + TypeScript + Vite + Element Plus + ECharts + Pinia
- **后端**: Go (Gin + GORM)
- **桌面**: Wails v2 (原生窗口)
- **数据库**: SQLite (默认，零配置) / MySQL (可选，支持切换)
- **AI**: MiniMax / OpenAI / DeepSeek / 通义千问 (可配置多模型)

## 快速开始

### 方式一：桌面应用（推荐）

1. 从 [Releases](../../releases) 下载对应系统的安装包
2. 双击运行，开箱即用
3. 在应用「设置」页面配置 AI 模型密钥

数据默认存储在本地 SQLite 文件中：
- **macOS**: `~/Library/Application Support/BaguAssistant/bagu_assistant.db`
- **Windows**: `%APPDATA%\BaguAssistant\bagu_assistant.db`
- **Linux**: `~/.local/share/BaguAssistant/bagu_assistant.db`

### 方式二：从源码构建桌面应用

```bash
# 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 克隆项目
git clone <repo-url>
cd 八股背诵学习助手

# 安装前端依赖
cd frontend
npm install
cd ..

# 构建桌面应用
wails build

# 产物在 build/bin/ 目录下
```

### 方式三：Web 服务模式（MySQL）

如果你需要 Web 部署或多设备同步，可以用传统的前后端分离方式运行：

```bash
# 1. 配置环境变量
cp backend/.env.example backend/.env
# 编辑 .env 设置 DB_TYPE=mysql 和其他必填项

# 2. 启动后端（纯服务器模式）
go run . --server

# 3. 启动前端（开发模式）
cd frontend
npm install
cp .env.example .env
npm run dev
```

### 方式四：Wails 开发模式

```bash
# 实时热重载开发
wails dev
```

## 功能概览

### 题库管理
- 题目 CRUD（支持 Markdown）
- JSON 批量导入题库
- 按分类/难度/掌握度/标签筛选
- 全局搜索 (Ctrl+K)

### 五种学习模式
- **闪卡模式**: 展示问题 → 翻转查看答案 → 自评掌握度
- **默写模式**: 展示问题 → 输入回答 → AI 批改打分
- **口述模式**: 展示问题 → 语音回答 → 转文字 → AI 批改
- **模拟面试**: AI 面试官对练
- **费曼学习法**: 教学式讲解 → AI 诊断知识盲区

### 学习反馈
- 正确/错误音效 + 浏览器震动
- 掌握度升降动画
- SM-2 间隔重复算法自动安排复习
- EXP 经验系统、等级、连续打卡

### 错题本
- 自动收录错题
- 错题模式分析
- 错题特训

### 知识区
- Markdown 知识文章管理
- JSON 批量导入
- 知识树可视化

### AI 能力
- 自由技术对话（流式输出）
- 智能批改打分
- 助记词生成
- 题目自动生成
- 费曼教学诊断
- 支持多模型切换 (MiniMax / OpenAI / DeepSeek / 通义千问)

### 学习统计
- 每日学习量折线图
- 分类掌握率雷达图
- 热力图 (365 天)
- 遗忘曲线分析
- 连续打卡天数

### 更多功能
- 学习路径（知识图谱）
- 考前冲刺模式
- 番茄钟专注
- 成就系统
- 每日挑战
- 智能学习推荐
- 主题切换（亮色/暗色）
- 数据导出/导入

## 数据库切换

应用默认使用 SQLite（零配置），如需切换到 MySQL：

设置环境变量或编辑 `.env` 文件：
```
DB_TYPE=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=bagu_assistant
```

## 自动更新

桌面应用支持自动检测新版本。配置 GitHub 仓库地址后：
1. 推送 tag：`git tag v1.1.0 && git push --tags`
2. GitHub Actions 自动构建三平台安装包并发布 Release
3. 用户端应用自动检测到新版本，一键更新

## JSON 导入格式

### 题库导入
```json
{
  "category": "Java基础",
  "questions": [
    {
      "title": "HashMap的底层原理是什么？",
      "answer": "HashMap基于数组+链表+红黑树...",
      "difficulty": 3,
      "tags": ["集合", "数据结构"]
    }
  ]
}
```

### 知识文章导入
```json
{
  "category": "计算机网络",
  "articles": [
    {
      "title": "TCP三次握手",
      "content": "## TCP三次握手过程\n...",
      "tags": ["TCP", "网络协议"]
    }
  ]
}
```

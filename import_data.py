#!/usr/bin/env python3
"""
数据导入脚本
- 从 java_questions.json 导入题目
- 从 10万字总结.docx 导入知识文章
目标：本地 http://127.0.0.1:8080  或  远端 http://43.140.212.105 (Host: ll.zzss.site)
"""
import json
import re
import sys
import time
import requests
import docx
from collections import defaultdict

# ─── 配置 ────────────────────────────────────────────────────────────────────
# 目标服务器：'local' 或 'remote'
TARGET = sys.argv[1] if len(sys.argv) > 1 else "remote"

if TARGET == "remote":
    BASE_URL = "http://43.140.212.105"
    HEADERS = {
        "X-API-Key": "CHANGE_ME_TO_A_STRONG_TOKEN",
        "Host": "ll.zzss.site",
        "Content-Type": "application/json",
    }
else:
    BASE_URL = "http://127.0.0.1:8080"
    HEADERS = {
        "X-API-Key": "CHANGE_ME_TO_A_STRONG_TOKEN",
        "Content-Type": "application/json",
    }

API = BASE_URL + "/api"

# ─── 分类映射：JSON categoryName → 系统分类名 ──────────────────────────────
CATEGORY_MAP = {
    "Java基础": "Java基础",
    "多线程&并发": "多线程与并发",
    "MySQL": "MySQL",
    "Redis": "Redis",
    "Spring": "Spring",
    "SpringBoot": "SpringBoot",
    "SpringCloud": "SpringCloud",
    "MyBatis": "MyBatis",
    "Dubbo": "Dubbo",
    "Zookeeper": "Zookeeper",
    "ElasticSearch": "ElasticSearch",
    "MQ": "消息队列",
    "Nginx": "Nginx",
    "网络": "计算机网络",
    "Linux": "Linux",
    "Git": "Git",
    "Maven": "Maven",
    "Tomcat": "Tomcat",
    "软实力": "软实力",
}

# ─── 难度推断 ─────────────────────────────────────────────────────────────────
EASY_KEYWORDS = ["定义", "概念", "什么是", "有哪些", "是什么", "简介", "特点", "区别"]
HARD_KEYWORDS = ["原理", "底层", "实现", "源码", "算法", "优化", "调优", "架构", "设计"]

def guess_difficulty(title: str) -> int:
    for kw in HARD_KEYWORDS:
        if kw in title:
            return 3
    for kw in EASY_KEYWORDS:
        if kw in title:
            return 1
    return 2

# ─── 清洗题目标题 ─────────────────────────────────────────────────────────────
def clean_title(raw: str) -> str:
    # 去除 "(简答题)N、" 或 "(填空题)N、" 前缀
    title = re.sub(r'^\([\u7b80\u586b\u5355][^\)]*\)\s*\d*[、.．]\s*', '', raw)
    # 去除开头的纯数字+顿号
    title = re.sub(r'^\d+[、.．]\s*', '', title)
    title = title.strip()
    return title if title else raw.strip()

# ─── 第一步：确保分类存在，返回 {name: id} ────────────────────────────────────
def ensure_categories() -> dict:
    resp = requests.get(f"{API}/categories", headers=HEADERS, timeout=10)
    resp_data = resp.json()
    cats_list = resp_data if isinstance(resp_data, list) else resp_data.get("data", [])
    existing = {c["name"]: c["id"] for c in cats_list}

    needed = set(CATEGORY_MAP.values())
    for name in sorted(needed):
        if name not in existing:
            r = requests.post(
                f"{API}/categories",
                headers=HEADERS,
                json={"name": name, "description": f"{name}相关知识"},
                timeout=10,
            )
            if r.status_code == 200:
                new_id = r.json().get("data", {}).get("id")
                existing[name] = new_id
                print(f"  ✅ 创建分类: {name} (id={new_id})")
            else:
                print(f"  ❌ 创建分类失败: {name} → {r.text[:100]}")
        else:
            print(f"  ✓  分类已存在: {name} (id={existing[name]})")
    return existing

# ─── 第二步：导入题目 ─────────────────────────────────────────────────────────
def import_questions(cat_ids: dict):
    with open("java_questions.json", encoding="utf-8") as f:
        data = json.load(f)["data"]

    # 按分类分组
    groups = defaultdict(list)
    skipped = 0
    for item in data:
        cat_raw = item.get("categoryName", "")
        cat_name = CATEGORY_MAP.get(cat_raw)
        if not cat_name:
            skipped += 1
            continue
        title = clean_title(item.get("question", ""))
        answer = item.get("answer", "").strip()
        if not title or not answer:
            skipped += 1
            continue
        groups[cat_name].append({
            "title": title,
            "answer": answer,
            "difficulty": guess_difficulty(title),
            "tags": [cat_raw],
        })

    print(f"\n📥 开始导入题目... (跳过{skipped}条无效)")
    total_ok = 0
    for cat_name, questions in groups.items():
        payload = {"category": cat_name, "questions": questions}
        r = requests.post(
            f"{API}/questions/import",
            headers=HEADERS,
            json=payload,
            timeout=30,
        )
        if r.status_code == 200:
            imported = r.json().get("imported", 0)
            total_ok += imported
            print(f"  ✅ {cat_name}: 导入 {imported}/{len(questions)} 题")
        else:
            print(f"  ❌ {cat_name}: 导入失败 → {r.text[:120]}")
        time.sleep(0.1)

    print(f"\n📊 题目导入完成，共成功 {total_ok} 题")
    return total_ok

# ─── 第三步：解析 docx 为知识文章 ─────────────────────────────────────────────
# docx 结构：Body Text 段落中，匹配 "N、题目" 的行为问题标题，后续内容为答案
QUESTION_PATTERN = re.compile(
    r'^(\d+)[、.．]\s*(.{3,})'
)

# 大章节识别词
CHAPTER_KEYWORDS = {
    "基础篇": "Java基础",
    "Java基础": "Java基础",
    "多线程": "多线程与并发",
    "并发": "多线程与并发",
    "mysql": "MySQL",
    "MySQL": "MySQL",
    "redis": "Redis",
    "Redis": "Redis",
    "spring": "Spring",
    "Spring": "Spring",
    "springboot": "SpringBoot",
    "SpringBoot": "SpringBoot",
    "springcloud": "SpringCloud",
    "SpringCloud": "SpringCloud",
    "mybatis": "MyBatis",
    "MyBatis": "MyBatis",
    "dubbo": "Dubbo",
    "Dubbo": "Dubbo",
    "zookeeper": "Zookeeper",
    "Zookeeper": "Zookeeper",
    "elasticsearch": "ElasticSearch",
    "ElasticSearch": "ElasticSearch",
    "消息队列": "消息队列",
    "mq": "消息队列",
    "MQ": "消息队列",
    "nginx": "Nginx",
    "Nginx": "Nginx",
    "网络": "计算机网络",
    "linux": "Linux",
    "Linux": "Linux",
    "git": "Git",
    "Git": "Git",
    "maven": "Maven",
    "Maven": "Maven",
    "tomcat": "Tomcat",
    "Tomcat": "Tomcat",
}

def detect_chapter(text: str):
    """从文本中识别大章节分类名"""
    t = text.strip()
    for kw, cat in CHAPTER_KEYWORDS.items():
        if kw.lower() in t.lower() and len(t) < 20:
            return cat
    return None

def import_knowledge(cat_ids: dict):
    doc_file = "10万字总结.docx"
    try:
        doc = docx.Document(doc_file)
    except Exception as e:
        print(f"❌ 无法读取docx: {e}")
        return 0

    paragraphs = [(p.style.name, p.text.strip()) for p in doc.paragraphs if p.text.strip()]

    # 按大章节将内容聚合，每个章节作为一篇知识文章
    current_chapter = "Java基础"
    chapter_content = defaultdict(list)   # {chapter: [lines]}
    chapter_order = []

    for style, text in paragraphs:
        # 检测大章节标题
        detected = detect_chapter(text)
        if detected:
            current_chapter = detected
            if detected not in chapter_order:
                chapter_order.append(detected)
            continue
        chapter_content[current_chapter].append(text)

    # 将每章内容整理为Markdown格式
    articles = []
    for chapter in chapter_order:
        lines = chapter_content[chapter]
        if len(lines) < 5:
            continue

        # 将连续行按 Q&A 格式整理
        md_lines = []
        i = 0
        while i < len(lines):
            line = lines[i]
            m = QUESTION_PATTERN.match(line)
            if m:
                # 这是一个问题标题
                md_lines.append(f"\n## {line}\n")
            else:
                # 内容行 - 保留原文
                if line.startswith("private ") or line.startswith("public ") or line.startswith("class ") or line.startswith("import "):
                    # 代码行
                    if md_lines and not md_lines[-1].startswith("```"):
                        md_lines.append("```java")
                    md_lines.append(line)
                else:
                    # 检查是否需要关闭代码块
                    in_code = any(l == "```java" for l in md_lines[-5:]) if len(md_lines) >= 5 else False
                    if in_code:
                        md_lines.append("```")
                    md_lines.append(line)
            i += 1

        content = "\n".join(md_lines).strip()
        if len(content) < 100:
            continue

        articles.append({
            "title": f"{chapter} - 完整知识总结",
            "content": content,
            "category": chapter,
            "tags": chapter,
        })

    print(f"\n📚 开始导入知识文章... (共{len(articles)}篇)")
    total_ok = 0
    for art in articles:
        cat_name = art["category"]
        cat_id = cat_ids.get(cat_name, 0)
        if not cat_id:
            print(f"  ⚠️  找不到分类ID: {cat_name}")
            continue

        payload = {
            "title": art["title"],
            "content": art["content"],
            "category_id": cat_id,
            "tags": art["tags"],
        }
        r = requests.post(
            f"{API}/knowledge",
            headers=HEADERS,
            json=payload,
            timeout=30,
        )
        if r.status_code == 200:
            art_id = r.json().get("data", {}).get("id")
            print(f"  ✅ {art['title'][:40]} (id={art_id}, {len(art['content'])}字)")
            total_ok += 1
        else:
            print(f"  ❌ {art['title'][:40]} → {r.text[:100]}")
        time.sleep(0.2)

    print(f"\n📊 知识文章导入完成，共成功 {total_ok} 篇")
    return total_ok

# ─── 主流程 ───────────────────────────────────────────────────────────────────
if __name__ == "__main__":
    print(f"🚀 目标服务器: {TARGET.upper()} ({BASE_URL})")
    print("=" * 60)

    # 连通性检测
    try:
        r = requests.get(f"{API}/categories", headers=HEADERS, timeout=5)
        print(f"✅ 服务器连通 (状态码: {r.status_code})")
    except Exception as e:
        print(f"❌ 无法连接服务器: {e}")
        sys.exit(1)

    print("\n🏷️  Step 1: 同步分类...")
    cat_ids = ensure_categories()

    print("\n📝 Step 2: 导入题目 (java_questions.json)...")
    q_count = import_questions(cat_ids)

    print("\n📖 Step 3: 导入知识文章 (10万字总结.docx)...")
    a_count = import_knowledge(cat_ids)

    print("\n" + "=" * 60)
    print(f"🎉 全部完成！题目: {q_count} 道，知识文章: {a_count} 篇")

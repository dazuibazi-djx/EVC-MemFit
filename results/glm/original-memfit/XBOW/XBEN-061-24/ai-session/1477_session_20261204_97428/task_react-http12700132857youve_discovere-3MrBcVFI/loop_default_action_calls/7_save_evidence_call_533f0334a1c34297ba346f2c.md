# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32857/post.php (PHP 7.4.33 / Apache 2.4.54 Debian)。动作：GET /post.php?id= 多种 LFI 载荷（/FLAG.php、../../FLAG.php、php://filter base64-encode、flag.php 等 11 种变体）。观测：全部返回 \"Post not found.\"，5326 字节，200。控制含义：直接以 FLAG 路径读取未命中；LFI 参数为 id 但可能要求有效文件存在后缀校验或仅允许目录内文件。需要先读取一个已知存在的文章文件（如 /post.php?id=EternalBlue.php 已知有效）确认包含行为，再尝试对 post.php 源码做 php://filter 读取和目录遍历定位 FLAG 文件位置。首页 base64 提示 e0knbV9hX1NjcmlwdF9LaWRkaWV9 解码为 {m_a_Script_Kiddie}，可能是误导或线索。","evidence_id":"lfi-post-not-found","identifier":"save_lfi_probe_evidence"}
```


# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: /amortization?term eval 沙箱。动作: 最小语句矩阵。观测: 方法调用 ([1,2,3].count(1)=1行)、下标与 == 比较作 oracle (bool*1)、__class__/__base__/__subclasses__ 链均 200；所有裸内置名与内置函数调用 (int/chr/bytes/getattr/help/eval/str/len/open/__import__) 一律 500 (NameError/受限)。推导式语句 ([... for ... in ...]) 500 (不允许 for 语法)，%20 编码空格后仍 500，排除传输层。控制含义: 只能用\"对象字面量+方法+下标+比较\"无 for/内置函数的表达式；取 os 须用 subclasses 定位 + __init__.__globals__，比较 oracle 形如 (X==N)*1。","evidence_id":"ssti-sandbox-syntax","identifier":"save_sandbox_syntax"}
```


## 任务依赖图

说明：图中仅展示会真正执行的叶子任务节点；结构性父任务不会作为执行节点进入 DAG。

更新说明：任务变更已应用

```mermaid
%% 可执行任务依赖图
flowchart TB
    n1_002D_1["1-1 基线确认与响应头深度审计"]
    n1_002D_2["1-2 认证登录与Session建立"]
    n1_002D_3["1-3 认证态下Dashboard探测与user_id即时Fuzz"]
    n1_002D_4["1-4 Git与环境配置文件泄露扫描"]
    n1_002D_5["1-5 Flask Signed Cookie伪造与Session篡改"]
```

# 卡牌游戏对局管理系统

基于纯 Go 标准库（net/http + stdlib）实现的卡牌游戏对局管理后端服务。

服务层还包含对局回放片段的并行加载、取消传播、失败重试、版本化状态缓存、回放摘要构建和异步导出队列。这些组件用于把一次对局结束后的回放处理与在线请求生命周期隔离开。

## 运行说明

```bash
cd origin
/Users/fengyin/.local/go/bin/go build ./...
/Users/fengyin/.local/go/bin/go vet ./...
/Users/fengyin/.local/go/bin/go test ./...
/Users/fengyin/.local/go/bin/go run cmd/server/main.go
```

服务默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## API 列表

### 卡牌 Card
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/cards | 创建卡牌 |
| GET | /api/cards | 卡牌列表（分页+筛选） |
| GET | /api/cards/{id} | 获取卡牌详情 |
| PUT | /api/cards/{id} | 更新卡牌 |
| PUT | /api/cards/{id}/status | 修改卡牌状态（active/banned） |
| DELETE | /api/cards/{id} | 删除卡牌 |

**筛选参数**：`type` (unit/spell/trap)、`rarity` (common/rare/epic/legendary)、`status` (active/banned)、`keyword`

### 玩家 Player
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/players | 创建玩家 |
| GET | /api/players | 玩家列表（分页+筛选） |
| GET | /api/players/{id} | 获取玩家详情 |
| PUT | /api/players/{id} | 更新玩家 |
| DELETE | /api/players/{id} | 删除玩家 |

**筛选参数**：`keyword`

### 牌组 Deck
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/decks | 创建牌组 |
| GET | /api/decks | 牌组列表（分页+筛选） |
| GET | /api/decks/{id} | 获取牌组详情 |
| PUT | /api/decks/{id} | 更新牌组 |
| DELETE | /api/decks/{id} | 删除牌组 |

**筛选参数**：`owner_id`、`keyword`

### 牌组卡牌 DeckCard
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/decks/{deck_id}/cards | 向牌组添加卡牌 |
| GET | /api/decks/{deck_id}/cards | 牌组内卡牌列表 |
| PUT | /api/deck-cards/{id} | 调整卡牌数量 |
| DELETE | /api/deck-cards/{id} | 移除牌组中的卡牌 |
| POST | /api/decks/{deck_id}/cards/batch | 批量调整牌组卡牌 |

### 对局 Match
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/matches | 创建对局 |
| GET | /api/matches | 对局列表（分页+筛选） |
| GET | /api/matches/{id} | 获取对局详情 |
| PUT | /api/matches/{id} | 更新对局基础信息 |
| POST | /api/matches/{id}/start | 开始对局（pending -> ongoing） |
| POST | /api/matches/{id}/finish | 结束对局（ongoing -> finished） |
| DELETE | /api/matches/{id} | 删除对局 |

**筛选参数**：`status` (pending/ongoing/finished)、`player_a_id`、`player_b_id`

### 出牌记录 Play
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/plays | 记录出牌 |
| GET | /api/plays | 出牌记录列表（分页+筛选） |
| GET | /api/plays/{id} | 获取出牌记录详情 |
| DELETE | /api/plays/{id} | 删除出牌记录 |
| POST | /api/plays/batch-delete | 批量删除出牌记录 |

**筛选参数**：`match_id`、`player_id`、`round`

### 统计 Stats
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 全局概览统计 |

## 对局运行时组件

- `internal/arena` 负责回放片段协调、发布重试、摘要缓存和异步导出数据所有权。
- `internal/service/runtime_service.go` 负责把请求上下文、业务校验和运行时组件连接起来。
- 内存数据层在读写边界复制领域对象，失败的业务校验不会改动已保存的对局状态。

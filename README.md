# Surge Rule Merge

一个用于合并 Surge 订阅配置和本地自定义规则的 Go 工具。

## 功能

- 从 Surge 订阅链接获取配置文件
- 读取项目文件夹下所有 `.rule` 文件
- 将自定义规则合并到订阅配置的 `[Rule]` 部分
- 保存合并后的配置到 `config` 目录

## 安装

```bash
go build -o surgerulemerge
```

## 使用方法

### 基本用法

```bash
./surgerulemerge -url "https://your-surge-subscription-url"
```

### 完整参数

```bash
./surgerulemerge -url "https://your-surge-subscription-url" \
                 -rules "./rules" \
                 -output "config/surge.conf"
```

### 参数说明

- `-url`: Surge 订阅链接（必需）
- `-rules`: 包含 `.rule` 文件的目录（默认：当前目录）
- `-output`: 输出配置文件路径（默认：`config/surge.conf`）

## 规则文件格式

在项目目录下创建 `.rule` 文件（例如 `rules/custom.rule`），格式如下：

```
# 注释行以 # 或 // 开头

# 广告拦截
DOMAIN-SUFFIX,googlesyndication.com,REJECT
DOMAIN-SUFFIX,doubleclick.net,REJECT

# 直连规则
DOMAIN-SUFFIX,baidu.com,DIRECT
DOMAIN-SUFFIX,qq.com,DIRECT

# 代理规则
DOMAIN-SUFFIX,google.com,Proxy
DOMAIN-SUFFIX,youtube.com,Proxy
```

## 工作原理

1. 从提供的订阅链接下载 Surge 配置
2. 扫描指定目录下所有 `.rule` 文件
3. 解析规则文件，跳过空行和注释
4. 将自定义规则插入到配置的 `[Rule]` 部分开头
5. 保存合并后的配置到输出文件

## 示例

```bash
# 1. 准备规则文件
mkdir -p rules
cat > rules/custom.rule << EOF
# My custom rules
DOMAIN-SUFFIX,example.com,DIRECT
DOMAIN-SUFFIX,test.com,Proxy
EOF

# 2. 运行合并工具
./surgerulemerge -url "https://your-subscription-url"

# 3. 生成的配置位于 config/surge.conf
```

## 注意事项

- 自定义规则会被插入到 `[Rule]` 部分的开头，具有更高的优先级
- 支持多个 `.rule` 文件，工具会自动合并所有规则
- 确保规则文件使用正确的 Surge 规则语法

## License

MIT

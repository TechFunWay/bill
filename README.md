# 账单

[![Release](https://img.shields.io/github/v/release/TechFunWay/bill)](https://github.com/TechFunWay/bill/releases/latest)
[![License](https://img.shields.io/github/license/TechFunWay/bill)](LICENSE)
[![Docker Pulls](https://img.shields.io/docker/pulls/techfunways/bill)](https://hub.docker.com/r/techfunways/bill)
[![Docker Image](https://img.shields.io/docker/v/techfunways/bill?sort=semver&label=docker%20image)](https://hub.docker.com/r/techfunways/bill/tags)

面向个人、家庭、合租、旅行和小团队的多用户账单应用。支持个人收支统计，以及多人共同记账、灵活分摊、余额计算和补差结算；在飞牛 fnOS 上可通过 NAS 账号一键登录。

> A multi-user bookkeeping app for individuals, families, roommates, travel groups and small teams: personal expense tracking, shared ledgers, flexible splitting and automatic settlement with the fewest transfers. Self-host with Docker, or deploy with one click on fnOS NAS.

## 界面预览

| 总览（深色主题） | 我的账本（浅色主题） |
| --- | --- |
| ![总览](docs/screenshots/pc-overview-dark.png) | ![我的账本](docs/screenshots/pc-ledgers-light.png) |

### 桌面端

| 我的账单 | 统计分析 |
| --- | --- |
| ![我的账单](docs/screenshots/pc-bills-light.png) | ![统计分析](docs/screenshots/pc-analysis-dark.png) |

| 共享账本详情 | 账户管理 |
| --- | --- |
| ![共享账本详情](docs/screenshots/pc-shared-light.png) | ![账户管理](docs/screenshots/pc-accounts-light.png) |

| 分类与标签 | 登录 |
| --- | --- |
| ![分类与标签](docs/screenshots/pc-categories-light.png) | ![登录](docs/screenshots/pc-login-dark.png) |

### 移动端

| 我的账本 | 我的账单 | 统计分析 |
| --- | --- | --- |
| <img src="docs/screenshots/mobile-ledgers.png" alt="移动端我的账本" width="240"> | <img src="docs/screenshots/mobile-bills-light.png" alt="移动端我的账单" width="240"> | <img src="docs/screenshots/mobile-analysis-dark.png" alt="移动端统计分析" width="240"> |

## 功能

### 个人记账

- 多用户与角色：开放注册可由管理员配置；第一个注册用户自动成为管理员
- 个人账本：个人账单必须归入账本，可按生活、交通、旅行等用途创建多个账本，支持排序、默认账本与归档
- 收支账户：支持银行卡（借记卡/信用卡）、微信、支付宝；银行卡卡号可暂不填写、稍后补充，仅保存指纹与尾号，不存完整卡号
- 信用卡账单日与还款日：信用卡可填写账单日与还款日，首页自动提醒本期还款日与应还金额
- 分类与标签：分类最多支持两级，上级分类自动继承收支类型；账单支持多标签、芯片移除与回车新增
- 个人账单：收入、支出、转账、账本、分类、标签、备注、时间、筛选、分页、CSV 导出
- 转账记账：记录账户之间的资金流转（例如用储蓄卡还信用卡），两个账户结余同步变化，不计入收支统计
- 账单导入：支持导入支付宝「交易流水证明 / 交易明细」CSV 与微信「微信支付账单明细」CSV 或 xlsx，自动识别编码与表头，重复账单自动跳过，中性交易（充值提现等）默认不计收支，退款与未完成交易自动冲抵，导入前可逐笔核对账本、账户与分类
- 图片附件：个人与共享账单均可上传最多 9 张图片，支持缩略图、大图预览与原图下载
- 个人分析：支持全部或指定账本，提供区间汇总、收支趋势、分类、账本、标签和星期分布

### 共享账本

- 共享账本：创建、邀请、接受/拒绝、成员管理和归档
- 共同记账：共同支出与共同收入，明确付款人或收款人
- 四种分摊：等额、固定金额、百分比、份额
- 自动补差：计算每位成员应收/应付，并给出较少转账次数的结算建议
- 结算记录：把实际转账计入余额，支持回溯删除

### 账号与安全

- 记住登录：登录有效期可在 1–365 天间配置，默认 30 天；未勾选记住登录为 24 小时会话
- 密码找回：通过密保问题重置密码
- 管理员能力：用户管理、系统配置、审计日志、账号安全、API Key、上传、版本与健康检查

### 界面与发行

- 响应式界面：PC 侧边栏、手机底部导航；移动端筛选条件折叠、账单卡片化与底部抽屉弹窗；支持浅色、深色和跟随系统
- 飞牛 fnOS：支持 NAS 账号授权登录与账号绑定、自定义服务端口、URL 网关应用入口
- 发行方式：本地二进制、Docker、全平台压缩包与飞牛 fnOS 安装包

金额在服务端以整数“分”存储，避免浮点计算误差。个人数据按 `user_id` 隔离；共享账本接口会校验成员身份和所有者权限。

## 安装与使用（零基础照着做）

### 0. 先搞懂一件事：它是网页服务

- 这个程序**没有桌面图标，也不是双击就出界面的软件**。它启动后是一个在电脑上后台运行的服务，你用**浏览器**（Chrome、Edge、Safari 都行）打开一个网址来使用。
- 启动时弹出的**黑色命令行窗口就是服务本身**，用的时候**别关它**——关掉窗口，网站就停了。
- 第一次打开要**注册**账号，**第一个注册的账号自动成为管理员**（拥有全部权限）。
- 双击`.exe`「看起来没反应」不是故障，请按下面「方式一：Windows」做一个小脚本启动它。

### 1. 选一种安装方式

| 你的情况 | 用哪个方式 | 一句话理由 |
|---|---|---|
| 有一台飞牛 NAS | [飞牛 fnOS](#6-方式五飞牛-fnos应用中心安装包) | 点几下装好，开机自启，手机随时访问 |
| 有 Docker（群晖/威联通/服务器/自己电脑） | [Docker](#5-方式四docker推荐-nas--服务器) | 一条命令，升级方便，数据不丢 |
| Windows 电脑，不想装任何东西 | [Windows](#2-方式一windows) | 解压即用 |
| Mac 电脑 | [macOS](#3-方式二macos) | 解压即用 |
| Linux 服务器 | [Linux](#4-方式三linux) | 解压即用，可配开机自启 |

下载渠道（五种方式都用这里的包）：

| 渠道 | 地址 |
|---|---|
| GitHub Releases（推荐） | <https://github.com/TechFunWay/bill/releases> —— 各平台压缩包、飞牛 `.fpk`、`docker-compose.yml` |
| Gitee 发行版 | <https://gitee.com/TechFunWay/bill/releases> —— 国内镜像，产物与 GitHub 一致 |
| Docker 镜像 | `docker pull techfunways/bill:latest`（amd64 / arm64 多平台） |
| 官网介绍页 | <https://techfunway.wycto.cn/fnapp/bill> |

**文件名怎么读**：`techfunway-bill-v<版本>-windows-amd64.zip`

- `windows` / `macos` / `linux` = 系统（`macos` 就是 macOS）
- `amd64` = Intel/AMD 的 64 位（绝大多数电脑）；`arm64` = ARM 64 位（Apple 芯片、部分 NAS）
- `.zip` 是 Windows 包，`.tar.gz` 是 macOS / Linux 包，`.fpk` 是飞牛安装包

### 2. 方式一：Windows

1. **下载** `techfunway-bill-v<版本>-windows-amd64.zip`。
2. **解压**：右键压缩包 → 解压到当前文件夹。**不要在压缩包里直接双击运行**，必须先解压。
   解压后目录里应该有这两样，**`bill.exe` 和 `www` 文件夹两个都不能少、不能分开**：

   ```
   techfunway-bill-v<版本>-windows-amd64\
   ├── bill.exe          ← 服务本体
   └── www\                ← 前端页面，缺了浏览器只会显示 404
   ```

3. **推荐：做一个启动脚本**（小白最稳，直接解决「双击没反应」）——
   在解压出来的目录里，右键 → 新建 → 文本文档 → 粘贴下面内容 → 保存 →
   把文件名连同扩展名改成 `启动.bat`（**扩展名一定要从 .txt 改成 .bat**）：

   ```bat
   @echo off
   cd /d "%~dp0"
   start "" http://localhost:8907
   bill.exe -data-dir .\data -web-dir .\www
   pause
   ```

   四行的意思：`cd /d "%~dp0"` 切到脚本所在的文件夹；`start` 用默认浏览器打开网址；
   第三行启动服务（`-data-dir .\data` 把数据放同目录 `data` 文件夹，`-web-dir .\www` 指向前端页面目录）；
   `pause` 让窗口在出错时不闪退，方便看报错。
4. **或者手动启动**：在解压目录的地址栏输入 `cmd` 回车，输入：

   ```bat
   bill.exe -data-dir .\data -web-dir .\www
   ```

   > 注意写 `bill.exe`，**不要写 `./bill.exe`**——`./` 是 Linux / macOS 的写法，Windows 命令行不认。
5. **成功的样子**：浏览器打开后出现「登录 / 注册」页面，就说明成功了。
   > 本应用日志只写进 `data\logs\` 文件夹、**默认不打印到黑色窗口**，所以窗口里可能一个字都没有，这是正常的，不是卡住了。
   > 只要浏览器能打开页面就对了；想看运行日志，打开 `data\logs\` 里最新的 `.log` 文件。
6. **关闭服务**：在那个黑色窗口按 `Ctrl + C`，或直接关掉窗口。
7. **让手机也能访问**：见下面[常见问题](#9-常见问题)里的「手机怎么访问」。

### 3. 方式二：macOS

1. **先看芯片**：苹果菜单 → 关于本机 → 「芯片」一栏。`Apple M1 / M2 / M3 / M4` 下载 `macos-arm64`；`Intel` 下载 `macos-amd64`。
2. **解压**：双击 `.tar.gz` 即自动解压出同名文件夹。
3. **第一次运行会被系统拦住**（应用未签名，属正常现象）：右键点 `bill` 文件 → 打开 → 再点「打开」。或用终端执行一次：`xattr -d com.apple.quarantine ./bill`。
4. **启动**：打开「终端」，`cd` 到解压出来的目录，执行：

   ```bash
   ./bill -data-dir ./data -web-dir ./www
   ```

   > 偷懒写法：在访达里把文件夹拖进终端窗口，会自动填好路径。
   > 本应用日志只写文件（`data/logs/`），终端里没有输出属正常。
5. **打开使用**：浏览器访问 <http://localhost:8907>，先点「立即注册」建管理员账号。

### 4. 方式三：Linux

1. **看架构**：`uname -m` —— `x86_64` 用 `linux-amd64`，`aarch64` 用 `linux-arm64`。
2. **解压并赋权**：

   ```bash
   tar -xzf techfunway-bill-v<版本>-linux-amd64.tar.gz
   cd techfunway-bill-v<版本>-linux-amd64
   chmod +x bill      # 不写这步会报 Permission denied
   ```

3. **前台试跑**：`./bill -data-dir ./data -web-dir ./www`，浏览器能打开就说明没问题，`Ctrl + C` 停掉。
4. **后台常驻（systemd）**：新建 `/etc/systemd/system/bill.service`：

   ```ini
   [Unit]
   Description=账单 (bill)
   After=network.target

   [Service]
   Type=simple
   WorkingDirectory=/opt/bill
   ExecStart=/opt/bill/bill -data-dir /opt/bill/data -web-dir /opt/bill/www
   Restart=always
   RestartSec=3
   User=bill

   [Install]
   WantedBy=multi-user.target
   ```

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now bill
   sudo systemctl status bill      # 看是否 active (running)
   ```

5. **放行端口**：`sudo ufw allow 8907/tcp`（Debian/Ubuntu）或 `sudo firewall-cmd --add-port=8907/tcp --permanent && sudo firewall-cmd --reload`（CentOS/RHEL）。

### 5. 方式四：Docker（推荐 NAS / 服务器）

1. **先装 Docker**：Windows / macOS 装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)，Linux 用 `curl -fsSL https://get.docker.com | sh`。装完等托盘图标变绿，或 `docker info` 能正常输出再继续。
2. **推荐用 compose**：新建一个文件夹，在里面创建 `docker-compose.yml`：

   ```yaml
   services:
     bill:
       image: techfunways/bill:latest
       container_name: techfunway-bill
       ports:
         - "8907:8907"          # 左边是电脑上的端口，右边是容器内端口，别改右边
       volumes:
         - bill-data:/app/data  # 数据目录；删容器不丢，删这个卷才丢
       environment:
         - ENV=release
         - DATA_DIR=/app/data
       restart: unless-stopped

   volumes:
     bill-data:
   ```

   ```bash
   docker compose up -d        # 启动
   docker compose logs -f      # 看日志，Ctrl+C 退出查看（不会停服务）
   docker compose down         # 停止（数据在 bill-data 卷里，不会丢）
   docker compose pull && docker compose up -d   # 升级
   ```

3. **或者一条命令**：

   ```bash
   docker run -d --name techfunway-bill \
     -p 8907:8907 \
     -v bill-data:/app/data \
     -e ENV=release -e DATA_DIR=/app/data \
     --restart unless-stopped \
     techfunways/bill:latest
   ```

4. **端口被占用**：改冒号**左边**的数字，例如 `-p 18907:8907`，然后访问 `http://localhost:18907`。改右边（容器内端口）会导致打不开，这是最常见的错误。
5. **数据在哪**：上面用的是命名卷 `bill-data`，`docker volume inspect bill-data` 能看到宿主机实际路径。**删容器不丢数据，删卷才丢。**

### 6. 方式五：飞牛 fnOS（应用中心安装包）

1. **看 CPU 架构**：飞牛「系统设置 → 关于」里看处理器。Intel / AMD 选 `amd64`，ARM 选 `arm64`。
2. **下载** `techfunway-bill_v<版本>_amd64.fpk`（Intel / AMD）或 `techfunway-bill_v<版本>_arm64.fpk`（ARM）。
3. **安装**：飞牛桌面 → 应用中心 → 右上角「手动安装」→ 选择下载的 `.fpk` → 等待完成。
4. **打开**：装好后桌面出现「账单」图标，点开即用。走飞牛统一网关，**不用记端口、不用自己输地址**。
5. **登录**：桌面网关入口支持「使用飞牛 NAS 登录」和应用账号密码；局域网 `http://<飞牛IP>:8907` 是独立直连入口，只支持应用账号密码注册登录，不暴露飞牛登录接口。
6. **数据位置**：存在飞牛的应用数据目录（`/vol1/@appdata/techfunway-bill/`），**卸载应用不会删数据**，重装 / 升级都不丢。

### 7. 启动参数逐项说明

用 `bill.exe -help`（macOS / Linux 用 `./bill -help`）可以随时看到全部参数。

| 参数 | 默认值 | 是干什么的 | 什么时候需要改 |
|---|---|---|---|
| `-port` | `8907` | 服务监听哪个端口，就是浏览器地址里 `:` 后面那个数字 | 端口被别的软件占用时改，例如 `-port 18907`，然后访问 `http://localhost:18907` |
| `-host` | 空（自动：本机回环 + 本机局域网 IPv4） | 直连端口监听地址。留空只监听 `127.0.0.1` 和本机各网卡的局域网 IPv4，**不监听 IPv6 全地址**（安全默认，飞牛应用中心审核要求） | 需要让局域网外的设备访问（含 IPv6 公网可达）时显式填 `0.0.0.0`（Go 会做 IPv4+IPv6 双栈监听，存在直接暴露风险，确认网络环境后再用）；填 `127.0.0.1` 只允许本机访问 |
| `-data-dir` | `./data` | **所有数据都放这个文件夹**：数据库、上传的图片附件、日志 | 想把数据放到别的盘（如 NAS 存储空间、D 盘）时改 |
| `-web-dir` | `./`（新版会自动找 `./www`） | 前端页面文件所在目录。发行包前端在 `www/` 子目录，**建议一律显式写 `-web-dir ./www`**，避免打开 404 | 一般**照写 `./www`**；把 `www` 挪到别处才需要改 |
| `-upload-dir` | `<数据目录>/uploads` | 单独指定上传文件的存放位置 | 想把附件和数据库分开放（如附件放大容量盘）时改 |
| `-logmode` | `release` | 日志详细程度；`debug` 会打印每个请求 | 排查问题时临时改成 `debug`，平时别动 |
| `-rate-limit` | `20` | 未登录接口每分钟最多请求几次，防刷 | 内网自用嫌慢可以设 `0`（不限） |
| `-cors-origin` | `*` | 允许哪些网址跨域调用接口 | 只在做二次开发、前后端分离部署时需要改 |
| `-log-retention-days` | `30` | 日志保留几天，超期自动删 | 想留更久就改大；`0` = 永久保留 |
| `-fnos-app` | 关 | 以飞牛统一网关模式运行（走 Unix Socket） | **只在飞牛上由安装包自动加**，手动部署不要用 |
| `-gateway-socket` | 空 | 飞牛网关 Socket 路径（配合 `-fnos-app`） | 同上，飞牛安装包自动填 |
| `-gateway-prefix` | `/app/techfunway-bill` | 飞牛网关路径前缀（配合 `-fnos-app`） | 同上，一般不改 |
| `-gateway-web-dir` | 空（回退 `web-dir`） | 飞牛网关前缀版前端目录 | 飞牛安装包自动设置为 `ui/`，直连版前端放在 `www/` |
| `-reset-admin-password` | — | 把管理员密码重置为 `admin123` 后退出 | 忘记管理员密码时用，**用完记得登录改掉** |
| `-version` | — | 打印版本号后退出 | 想知道装的是哪个版本 |
| `-help` / `-h` | — | 打印全部参数说明后退出 | 忘了参数怎么写 |

> 账单没有 `-log-console` / `-device-type` / `-disable-stats` 这几个命令行参数（日志固定写文件）。想关闭匿名统计，请用环境变量 `DISABLE_STATS=true`（见下表）。

**环境变量对照表**：同名环境变量优先级**高于**命令行参数（Docker 里就是靠它传参）。

| 环境变量 | 对应参数 | 说明 |
|---|---|---|
| `PORT` | `-port` | 监听端口 |
| `HOST` | `-host` | 直连端口监听地址；留空=仅本机回环+局域网 IPv4，`0.0.0.0`=全部地址（含 IPv6，公网可达） |
| `DATA_DIR` | `-data-dir` | 数据目录 |
| `DB_PATH` | 无 | 直接指定数据库文件路径（默认 `<数据目录>/db/bill.db`） |
| `WEB_DIR` | `-web-dir` | 前端目录；设了就不再自动探测 |
| `ENV` | `-logmode` | `release` / `debug` |
| `RATE_LIMIT` | `-rate-limit` | 未登录接口限流 |
| `CORS_ORIGIN` | `-cors-origin` | 允许的跨域来源 |
| `LOG_RETENTION_DAYS` | `-log-retention-days` | 日志保留天数 |
| `DISABLE_STATS` | 无 | 设 `1` 或 `true` 关闭匿名统计上报 |

**常用组合示例**（每条都写明做了什么）：

```bat
:: Windows：换成 18907 端口，数据放 D 盘（避开系统盘）
bill.exe -port 18907 -data-dir D:\bill-data -web-dir .\www
```

```bash
# macOS / Linux：换端口 + 打开调试日志（排查问题时用）
./bill -port 18907 -data-dir ./data -web-dir ./www -logmode debug

# 只想知道版本
./bill -version
```

### 8. 数据存在哪、怎么备份、怎么升级

数据全部在 `-data-dir` 指定的目录里（默认 `./data`）：

```
data/
├── db/bill.db      ← 数据库（账号、业务数据、系统配置全在这）
├── uploads/          ← 上传的图片与附件
├── logs/             ← 运行日志
└── backups/          ← 应用内「备份」生成的快照
```

- **备份**：停服务后把整个 `data` 目录复制走即可；也可以在应用内「系统管理 → 备份」点一下生成快照，或把备份下载到本地（`.db` 文件）。
- **恢复**：应用内「系统管理 → 备份 → 恢复」可以从**本地上传**一个 `.db` 备份文件恢复，恢复前会自动做一次安全快照，失败不会改动现有数据。换电脑迁移就用这个。
- **升级**：替换掉 `bill`（Windows 是 `bill.exe`）与 `www` 目录（或 `docker compose pull && up -d`），**`data` 目录一个字都不要动**，重启后会自动迁移数据库结构，数据不会丢。

### 9. 常见问题

**① 双击 `bill.exe` 没反应 / 窗口一闪就没了**
→ 它是后台服务，不是桌面软件，双击不带界面（而且账单的日志不打印到窗口，看起来更像没反应）。用 `启动.bat` 启动，然后直接看浏览器。想看报错就在该目录开命令行运行 `bill.exe -data-dir .\data -web-dir .\www`，或打开 `data\logs\` 里最新的日志文件。

**② 能启动，但浏览器打开是 `404 page not found`（最常见）**
→ 几乎都是前端目录没找对：发行包前端放在 `www\` 子目录，而程序的 `-web-dir` 默认是 `./`（当前目录），在 `./` 下找不到 `index.html`，所以所有页面都 404。
**解决：启动命令显式带上 `-web-dir ./www`（Windows 写 `-web-dir .\www`）**，`启动.bat` 里也要带。新版程序已能自动探测 `./www`，但显式写最保险。别忘了 `www` 文件夹要和 `bill.exe` 放在同一级目录。

**③ 提示端口被占用（`address already in use` / `bind: address already in use`）**
→ 8907 被别的程序占了。换一个端口启动：`bill.exe -port 18907 -web-dir .\www`，然后访问 `http://localhost:18907`。

**④ 忘记管理员密码**
→ 在数据目录所在机器上执行 `bill.exe -reset-admin-password -data-dir .\data`，密码会被重置为 `admin123`，登录后请立刻改掉。

**⑤ 手机怎么访问**
→ 手机和电脑连**同一个 WiFi**，在手机浏览器打开 `http://<电脑的局域网IP>:8907`，例如 `http://192.168.1.10:8907`。查本机 IP：Windows 命令行输入 `ipconfig`，找「IPv4 地址」；macOS / Linux 用 `ifconfig` 或 `ip addr`。

**⑥ Windows 防火墙拦住 / 手机打不开**
→ 第一次启动时如果弹出「是否允许访问网络」，一定要点**允许**。已经点了拒绝的话，去「Windows 安全中心 → 防火墙和网络保护 → 允许应用通过防火墙」里把 `bill.exe` 勾上（专用网络即可）。

**⑦ 升级会不会丢数据**
→ 不会，只要不动 `data` 目录。升级只替换程序与前端文件。

## 技术栈

- 后端：Go、Gin、GORM、SQLite（WAL）
- 前端：Vue 3、TypeScript、Vite、Pinia、Tailwind CSS
- 默认端口：`8907`
- 默认数据库：`data/db/bill.db`

## 本地运行

需要 Go、Node.js 20+ 和 npm。

```bash
make dev
```

浏览器访问 `http://localhost:8907`，首次注册的账号会自动成为管理员。
如果 `8907` 已被其他进程监听，`make dev` 会先停止该监听进程，再启动新的开发服务。

也可以分别运行：

```bash
# 终端一：后端
make start

# 终端二：前端开发服务器
cd web
npm ci
npm run dev
```

Vite 开发服务器会把 `/api` 和 `/uploads` 代理到 `http://localhost:8907`。

## 构建与测试

```bash
# 后端测试与静态检查
cd server
go test ./...
go vet ./...

# 前端类型检查与生产构建
cd web
npm ci
npm run build

# 完整构建，前端产物会复制到 server/static/dist
make build
```

## 发行

```bash
make build-all      # Linux、macOS、Windows
make build-docker   # 从 build-all 产物离线构建当前架构的 techfunways/bill 本地镜像
make fnpack         # 飞牛 fnOS x86/arm64 签名双入口包，使用本机 zig cc 与 fnpack
```

发行产物位于 `release/<VERSION>/`，其中包含两个可直接部署的 compose 文件：

```bash
cd release/<VERSION>

# 指定版本：镜像标签已替换为当前版本，稳定部署
docker compose up -d

# latest 自动更新：配合 Watchtower 自动拉取新镜像并重启
docker compose -f docker-compose.latest.yml up -d
```

## 共享账本计算规则

共同支出中，付款人的余额增加，各参与人的分摊额从余额扣除；共同收入中，收款人代表钱实际到账的一方，余额先减少（视为代收），各参与人的应得份额再加入余额。正余额表示应收，负余额表示应付。共同结余等于共同收入减去共同支出，为正表示池内有盈余、为负表示支出仍在由成员垫付。记录结算时，付款成员必须是当前欠款方（负余额）、收款成员必须是当前应收方（正余额），方向不符会被拒绝；结算后双方余额同步抵消。新建共同收入时默认 100% 归收款人，属共同收入可手动勾选其他成员一起分摊。

## 管理

管理员可在系统配置中关闭新用户注册、修改站点名称、设置记住登录有效天数和日志保留天数；也可管理用户状态、角色、密码及查看操作审计。运行日志默认保留最近 30 天，按 `logs/YYYYMM/info_YYYYMMDD.log`、`logs/YYYYMM/error_YYYYMMDD.log` 等格式写入数据目录，不输出到控制台。启动参数详见：

```bash
./bill -help
```

## 支持

如果「账单」对你有帮助，欢迎请作者喝杯咖啡～

| 微信支付 |
| --- |
| <img src="docs/wechat-qr.png" alt="微信支付收款码" width="280"> |

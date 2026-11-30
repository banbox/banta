# BanTA 技术分析库
**banta**是一个高性能的技术分析指标库，支持状态缓存/并行计算两种模式。旨在提供**高自由度、高性能、简洁易用**的指标框架。

[![DeepWiki问答](https://deepwiki.com/badge.svg)](https://deepwiki.com/banbox/banta)

* **状态缓存模式：** 在每个K线上更新并缓存，无需重新计算历史数据，指标计算结果全局重用；类似TradingView
* **并行计算模式：** 一次性计算所有K线，无缓存，收到新K线需再次重新计算；类似ta-lib
* **nan值兼容：** 智能忽略输入数据中间的nan值，后续计算继续使用之前的状态
* **严格测试：** 每个指标都使用各种条件单元测试验证，并和常见指标库结果对比
* **轻量无依赖：** 仅使用golang，无任何依赖包
* **支持python：** 已通过gopy打包为bbta包，可直接从python中导入使用

## 支持的指标
#### 和常见指标平台结果一致性对比
| banta       | MyTT | TA-lib Class | TA-lib Metastock | Pandas-TA | TradingView |
|-------------|:----:|:------------:|:----------------:|:---------:|:-----------:| 
| AvgPrice    |  ✔   |      ✔       |        ✔         |     ✔     |      ✔      |
| Sum         |  ✔   |      ✔       |        ✔         |     ✔     |      ✔      |
| SMA         |  T1  |      ✔       |        ✔         |     ✔     |      ✔      |
| EMA         |  T1  |      T1      |        ✔         |     ✔     |     T2      |
| EMABy1      |  ✔   |      T1      |        T2        |    T2     |     T3      |
| RMA         |  --  |      --      |        --        |    T1     |     --      |
| VWMA        |  --  |      --      |        --        |     ✔     |      ✔      |
| WMA         |  ✔   |      ✔       |        ✔         |     ✔     |      ✔      |
| HMA         |  --  |      --      |        --        |     ✔     |      ✔      |
| TR          |  --  |      ✔       |        ✔         |     ✔     |     --      |
| ATR         |  T1  |      ✔       |        ✔         |    T2     |     T3      |
| MACD        |  T1  |      T2      |        T1        |     ✔     |     T3      |
| RSI         |  T1  |      ✔       |        ✔         |    T2     |     T3      |
| KDJ         |  T1  |      T2      |        T1        |    T3     |      ✔      |
| Stoch       |  --  |      ✔       |        ✔         |    --     |      ✔      |
| BBANDS      |  ✔   |      ✔       |        ✔         |     ✔     |      ✔      |
| Aroon       |  --  |      ✔       |        ✔         |     ✔     |     T1      |
| ADX         |  --  |      ✔       |        ✔         |    T1     |     T2      |
| ADXBy1      |  --  |      T1      |        T1        |    T2     |      ✔      |
| PluMinDI    |  --  |      ✔       |        ✔         |    --     |     --      |
| PluMinDM    |  --  |      ✔       |        ✔         |    --     |     --      |
| ROC         |  ✔   |      ✔       |        ✔         |    --     |      ✔      |
| TNR/ER      |  --  |      --      |        --        |    --     |     --      |
| CCI         |  ✔   |      ✔       |        ✔         |     ✔     |      ✔      |
| CMF         |  --  |      --      |        --        |     ✔     |      ✔      |
| KAMA        |  --  |      ✔       |        ✔         |    T1     |     ✔~      |
| WillR       |  --  |      ✔       |        ✔         |     ✔     |      ✔      |
| StochRSI    |  --  |      ✔       |        ✔         |     ✔     |     ✔~      |
| MFI         |  ✔   |      ✔       |        ✔         |     ✔     |      ✔      |
| RMI         |  --  |      --      |        --        |    --     |     ✔~      |
| CTI         |  --  |      --      |        --        |     ✔     |     T1      |
| LinReg      |  --  |      --      |        --        |     ✔     |      ?      |
| CMO         |  --  |      ✔       |        ✔         |     ✔     |     T1      |
| CMOBy1      |  --  |      T1      |        T1        |    T1     |      ✔      |
| CHOP        |  --  |      --      |        --        |     ✔     |     T1      |
| ALMA        |  --  |      --      |        --        |     ✔     |     T1      |
| Stiffness   |  --  |      --      |        --        |    --     |      ✔      |
| PercentRank |  --  |      --      |        --        |    --     |     ✔~      |
| CRSI        |  --  |      --      |        --        |    --     |     ✔~      |
| CRSIBy1     |  --  |  community   |        --        |    --     |     --      |
| DV          |  --  |      --      |        --        |    --     |     --      |
| UTBot       |  --  |      --      |        --        |    --     |      ✔      |
| STC         |  --  |      --      |        --        |    --     |      ✔      |
| EhlersMAMA  |  --  |      ✔~      |        ✔~        |     ✔~    |      ✔~     |
| FisherTransform | -- |    --      |        --        |     ✔     |      ✔      |
| WilderDX    |  --  |      ✔       |        ✔         |     ✔     |      ✔      |
| StandardVPCI|  --  |      --      |        --        |     ✔     |      ✔      |
| SupertrendDir | -- |      --      |        --        |     ✔     |      ✔      |
| VolumeDelta / CVD / RollingCVD / SessionCVD | -- | -- | -- | -- |     ✔      |
| TakerBuyRatio / AvgTradeQuote / AvgTradeSize | -- | -- | -- | -- |    --     |
| SessionVWAP / SessionVWAPBands / WeeklyVWAP | -- | -- | -- |  ✔  |     ✔      |
| BarsSince / ValueWhen / Cum / Rising / Falling | -- | -- | -- | -- |   ✔      |
| DailyPivotPoints (Classic/Fib/Camarilla/Woodie) | -- | -- | -- | -- |  ✔      |
| ChandelierExit / SqueezeMomentum / Alligator / Fractals | -- | -- | -- | ✔ | ✔ |
| Vortex / PPO / WaveTrend / QQE / SSLChannel | -- | ✔~ | ✔~ |  ✔  |     ✔      |
| WaddahAttar / McGinleyDynamic / ElderRay / RollingVolumeProfile | -- | -- | -- | ✔ | ✔ |
| CDLDOJI / CDLMARUBOZU / CDLHARAMI / CDLEVENINGSTAR / CDL3WHITESOLDIERS / CDL3BLACKCROWS / CDLPIERCING / CDLDARKCLOUDCOVER | -- | ✔~ | ✔~ | ✔~ | ✔~ |
| Kalman1D / KalmanTrend / LaguerreFilter / LaguerreRSI / Butterworth2 / GaussianFilter | -- | -- | -- | ✔~ | ✔ |
| ZScore / Skew / Kurt / RollingQuantile / RollingBeta / RSquare | -- | -- | -- | ✔ | ✔ |
| Hurst / FDI / ShannonEntropy / ParkinsonVol / GarmanKlassVol / YangZhangVol | -- | -- | -- | ✔~ | ✔ |
| LorentzianKNN / RollingKMeans3 | -- | -- | -- | -- | ✔ |
```text
-- 此平台没有该指标
✔  和此平台计算结果一致
✔~ 和此平台计算结果基本一致(有一定偏差)
Ti  和此平台计算结果不一致 
```

### 标准变体与直接序列（`*Series`）便捷函数
* **标准指标实现（保留旧同名函数兼容历史策略）：** `EhlersMAMA(src, fastLimit, slowLimit)` 基于 Hilbert 相位变化率自适应计算 `(mama, fama)`；`FisherTransform(high, low, period)` 含 `0.33/0.67` 递推平滑、`±0.999` 截断并返回 `(fisher, trigger)`；`WilderDX(high, low, close, period)` 提供 Wilder 平滑版 `DX`；`StandardVPCI(close, volume, shortPeriod, longPeriod)` 按 `VPC × VPR × VM` 计算标准量价确认指标；`SupertrendDir(high, low, close, period, multiplier)` 返回 `(line, dir)`（多头 `+1`、空头 `-1`、预热期 `NaN`）。
* **直接传 `*Series` 便捷函数：** `WillRHL`、`MFIHLCV`、`CHOPHLC`、`CMFHLCV`、`ADLHLCV`、`EFICV` 支持直接传入自定义或辅助周期 `*Series`，无需构造完整 `*BarEnv`。
* **原生订单流（Orderflow）指标：** 基于 K 线原生 `Volume`、`BuyVolume`、`Quote`、`TradeNum` 提供流式与向量成对实现：`VolumeDelta(volume, buyVolume)` / `EnvVolumeDelta(e)`（单根净主动买量 `2*buyVolume - volume`）、`CVD(volume, buyVolume)` / `EnvCVD(e)`（跳过孤立 `NaN` 的累计成交量差）、`RollingCVD(volume, buyVolume, period)` / `EnvRollingCVD(e, period)`（滚动窗口净主动买量）、`SessionCVD(e, anchorMinutesUTC)` / `tav.SessionCVD(times, volume, buyVolume, anchorMinutesUTC)`（按固定 UTC 分钟锚点日切重置的会话 CVD）、`TakerBuyRatio(volume, buyVolume, period)` / `EnvTakerBuyRatio(e, period)`（主动买入占比，零成交量输出 `NaN`）、`AvgTradeQuote(quote, tradeNum, period)` / `EnvAvgTradeQuote(e, period)` 与 `AvgTradeSize(volume, tradeNum, period)` / `EnvAvgTradeSize(e, period)`（笔均成交额/成交量，零笔数输出 `NaN`）。
* **锚定会话/周内 VWAP 与日枢轴点：** `SessionVWAP(e, anchorMinutesUTC)` 与 `SessionVWAPBands(e, anchorMinutesUTC, mult)` 按每日固定 UTC 分钟锚点自动重置累计成交量加权均价及容量加权标准差通道 `(vwap, upper, lower)`；`WeeklyVWAP(e)` 按 UTC 周一 `00:00` 重置；`DailyPivotPoints(e, method, anchorMinutesUTC)` 无前视地基于上一完整日桶输出 `(P, R1, R2, R3, S1, S2, S3)`，支持 `"classic"`、`"fibonacci"`、`"camarilla"`、`"woodie"`。
* **PineScript 序列状态算子与高频现代趋势/筹码/K 线形态：** 提供 `BarsSince(cond)`、`ValueWhen(cond, src, occurrence)`、`Cum(src)`、`Rising(src, length)`、`Falling(src, length)`；现代趋势/动量/波动/筹码指标 `ChandelierExit`、`SqueezeMomentum`、`Alligator`、`Fractals`、`Vortex`、`PPO`、`WaveTrend`、`QQE`、`SSLChannel`、`WaddahAttar`、`McGinleyDynamic`、`ElderRay`、`RollingVolumeProfile`（滚动价格分箱输出 `(poc, vah, val)`）；以及 K 线形态 `CDLDOJI`、`CDLMARUBOZU`、`CDLHARAMI`、`CDLEVENINGSTAR`、`CDL3WHITESOLDIERS`、`CDL3BLACKCROWS`、`CDLPIERCING`、`CDLDARKCLOUDCOVER`（均在 `tav` 中同步提供纯切片向量版）。
* **纯确定性在线统计、信号处理滤波、OHLC 波动率与近邻聚类指标：** 提供 `O(1)` 递推滤波器 `Kalman1D(src, processNoise, measNoise)`、`KalmanTrend(src, processNoise, measNoise)`（输出 `(level, velocity)`）、`LaguerreFilter(src, gamma)`、`LaguerreRSI(src, gamma)`（`0..100`）、`Butterworth2(src, period)`、`GaussianFilter(src, period, poles)`（`poles ∈ [1, 4]`）；滚动统计与自相似结构 `ZScore`（`ddof=0`，零标准差输出 `0`）、`Skew`、`Kurt`、`RollingQuantile`、`RollingBeta`（输出 `(beta, alpha)`）、`RSquare`、`Hurst`（R/S 重标极差赫斯特指数）、`FDI`（Sevcik 分形维数 $\in [1, 2]$）、`ShannonEntropy`（归一化等宽分箱香农熵 $\in [0, 1]$）；高低开收波动率 `ParkinsonVol`、`GarmanKlassVol`、`YangZhangVol`；以及严格无前视洛伦兹近邻打分 `LorentzianKNN(close, f1, f2, f3, f4, lookback, k, horizon, stride)`（支持 2~4 个非 `nil` 特征，输出 `[-k, +k]`）与零随机种子一维三档聚类 `RollingKMeans3(src, period, maxIter)`（输出 `(cluster, lowCentroid, midCentroid, highCentroid)`）。
* **非时间轴合成 K 线构建器（Synthetic Bar Builders）：** 成对提供流式（`banta`）与纯切片向量（`tav`）实现：`RenkoBuilder`（`NewRenkoFixed`、`NewRenkoPct`、严格基于上一完整源 K 线 Wilder ATR 的无前视 `NewRenkoATR`，支持经典双砖反转与 `WithWicks(true)` 影线路径）/ `tav.RenkoFixed`、`tav.RenkoPct`、`tav.RenkoATR`；等高/等比例振幅 K 线 `RangeBarBuilder`（`NewRangeBarBuilder`、`NewRangeBarPct`）/ `tav.RangeBars`、`tav.RangeBarsPct`；等成交量 K 线 `VolumeBarBuilder`（`NewVolumeBarBuilder`）/ `tav.VolumeBars`；以及等成交额 K 线 `DollarBarBuilder`（`NewDollarBarBuilder`，`quote <= 0` 时回退 `close * volume`）/ `tav.DollarBars`（返回含源索引映射 `SrcIdx` 的 `tav.SyntheticBarSlice`）。单根源 K 线连续触发多根合成砖时自动分配严格递增时间戳并逐砖回调 `onBrick(env)`，保证流式指标与 `tav.*` 逐砖一致且支持 `Clone()` 完整隔离。

## 如何使用(带状态缓存)
```go
import (
	"fmt"
	ta "github.com/banbox/banta"
)

var envMap = make(map[string]*ta.BarEnv)

func OnBar(symbol string, timeframe string, bar *ta.Kline) {
	envKey := fmt.Sprintf("%s_%s", symbol, timeframe)
	e, ok := envMap[envKey]
	if !ok {
		e = &ta.BarEnv{
			TimeFrame: timeframe,
			BarNum:    1,
		}
		envMap[envKey] = e
	}
	e.OnBar(bar.Time, bar.Open, bar.High, bar.Low, bar.Close, bar.Volume, bar.Quote, bar.BuyVolume, bar.TradeNum)
	ma5 := ta.SMA(e.Close, 5)
	ma30 := ta.SMA(e.Close, 30)
	atr := ta.ATR(e.High, e.Low, e.Close, 14).Get(0)
	xnum := ta.Cross(ma5, ma30)
	if xnum == 1 {
		// ma5 cross up ma30
		curPrice := e.Close.Get(0) // or bar.Close
		stopLoss := curPrice - atr
		fmt.Printf("open long at %f, stoploss: %f", curPrice, stopLoss)
	} else if xnum == -1 {
		// ma5 cross down ma30
		curPrice := e.Close.Get(0)
		fmt.Printf("close long at %f", curPrice)
	}
	kdjRes := ta.KDJ(e.High, e.Low, e.Close, 9, 3, 3).Cols
	k, d := kdjRes[0], kdjRes[1]
}
```
### Ichimoku 的周期与取值
`Ichimoku(high, low, close, conversion, base, span)` 按 bar 数解释周期，返回转换线、基准线、span A、span B 和滞后收盘价。等长输入和正周期时仅扫描当前窗口，不重算全部历史；span A/B 不前移，滞后线取 base 根 bar 前的 close，与 `tav.Ichimoku` 保持一致。窗口最早值为 NaN 时对应极值仍为 NaN，后续 NaN 按比较规则忽略。历史裁剪后按保留历史判断预热；同一 close 和参数在同 bar 内复用首次调用结果。

### 全量转增量状态机与 `Cut` 零漂移保证
所有流式状态指标（包括递归型 `PMAX`、`KeltnerChannel`、`KeltnerWBand`、`VIDYA`、`SSF`、`MAMA` 以及窗口型 `Donchian`、`DonchianPBand`、`WilliamsPercent`、`Fisher`、`Correlation`、`KST`、`DX`、`VPCI`）均采用 `O(1)` 或 `O(period)` 增量状态推进/局部窗口读取，不再每 bar 拷贝整段 `Series.Data` 调 `tav.*` 全量重算；即使长周期实盘/回测多次触发 `Series.Cut` 裁剪历史缓存，递归状态与跨序列对齐（如 `Close` 与 `Volume`）也保持与未裁剪全历史 `tav.*` 逐根一致，并通过 `DupMore` 保证 `BarEnv.Clone()` 状态完全隔离。

### 核心理念
传统的技术分析库比如`ta-lib`和`pandas-ta`这些库非常流行，也进行了很多性能优化，在一次性计算几百上千跟K线时速度非常快。  
但在你的机器人实盘运行使用这些库时，每次收到新的K线都要同时传入前面几百个K线数据，如果运行的标的更多一些，或者如果在1m甚至1s上运行时，计算延迟就会大到无法忍受。  
很多人都用过TradingView，它使用的PineScript就是一个基于事件的技术分析引擎；它不会在收到一根新K线时重新运行前面的K线，而是使用前面缓存的结果。  
这也是`BanTA`的设计理念，基于事件，每收到一个K线运行一次，使用前面缓存的结果。

#### BanTA中状态缓存是如何实现的
在`BanTA`中，状态缓存的核心是`Series`序列类型，基本上所有返回值都是序列，`Series`中有`Data []float64`字段，它记录了当前指标在每个K线的值。  
最常用的`e.Close`就是收盘价序列，`e.Close.Get(0)`就是`float64`类型的当前收盘价；  
计算均值也很简单：`ma5 := ta.SMA(e.Close, 5)`，返回的ma5也是一个序列；  
有些指标如KDJ一般返回k和d两个字段`kdjRes := ta.KDJ(e.High, e.Low, e.Close, 9, 3, 3).Cols`，可以从`Cols`中得到两个序列组成的数组。


## 如何使用（并行计算）
```go
import (
	"github.com/banbox/banta/tav"
)

func main(){
	highArr := []float64{1.01, 1.01, 1.02, 0.996, 0.98, 0.993, 0.99, 1.0, 1.02}
    lowArr := []float64{0.99, 1.0, 1.0, 0.98, 0.965, 0.98, 0.98, 0.984, 1.0}
	closeArr := []float64{1.0, 1.01, 1.0, 0.99, 0.97, 0.981, 0.988, 0.992, 1.002}
	sma := tav.SMA(closeArr, 5)
    ma30 := tav.SMA(closeArr, 30)
    atr := tav.ATR(highArr, lowArr, closeArr, 14)
    xArr := tav.Cross(ma5, ma30)
	
}
```
### 提示
建议您在进行研究时使用并行计算一次性获取指标计算结果，在实盘或基于事件驱动回测时使用带状态指标，效率更高。

## Python安装
```shell
pip install bbta
```
仅支持python8及以上版本，暂不支持macos和windows下python13

## Python使用带状态指标

```python
from bbta import ta

# 1. 创建环境
# BarEnv 用于管理状态，在每个时间周期/交易对上创建一个即可
env = ta.BarEnv(TimeFrame="1m")

# 2. 准备K线数据
# (时间戳ms, 开, 高, 低, 收, 交易量)
klines = [
    (1672531200000, 100, 102, 99, 101, 1000), (1672531260000, 101, 103, 100, 102, 1200),
    (1672531320000, 102, 105, 101, 104, 1500), (1672531380000, 104, 105, 103, 103, 1300),
    (1672531440000, 103, 104, 102, 103, 1100), (1672531500000, 103, 106, 103, 105, 1600),
    (1672531560000, 105, 107, 104, 106, 1800), (1672531620000, 106, 106, 102, 103, 2000),
    (1672531680000, 103, 104, 101, 102, 1700), (1672531740000, 102, 103, 100, 101, 1400),
]

# 3. 模拟K线推送
# 在实盘中，每收到一根新K线就调用一次 OnBar
for kline in klines:
    ts, o, h, l, c, v = kline
    env.OnBar(ts, o, h, l, c, v, 0, 0, 0)

    # 4. 计算指标
    ma5 = ta.Series(ta.SMA(env.Close, 5))
    ma30 = ta.Series(ta.SMA(env.Close, 30))

    # 获取最新值
    ma5_val = ma5.Get(0)
    ma30_val = ma30.Get(0)
    print(f"Close={c:.2f}, MA5={ma5_val:.2f}, MA30={ma30_val:.2f}")

```

## Python使用并行计算指标
```python
from bbta import tav, go

# 1. 准备数据
# 并行计算模式的函数接收 go.Slice_float64 类型
# 我们可以从python list创建
high_py = [102.0, 103.0, 105.0, 105.0, 104.0, 106.0, 107.0, 106.0, 104.0, 103.0]
low_py = [99.0, 100.0, 101.0, 103.0, 102.0, 103.0, 104.0, 102.0, 101.0, 100.0]
close_py = [101.0, 102.0, 104.0, 103.0, 103.0, 105.0, 106.0, 103.0, 102.0, 101.0]

high = go.Slice_float64(high_py)
low = go.Slice_float64(low_py)
close = go.Slice_float64(close_py)

# 2. 一次性计算所有指标
# 返回结果也是 go.Slice 类型
ma5 = tav.SMA(close, 5)
atr = tav.ATR(high, low, close, 14)

# 3. 查看结果
# 可以转为python list查看
print(f"Close: {list(close)[-5:]}")
print(f"MA5:   {[f'{x:.2f}' for x in list(ma5)[-5:]]}")
print(f"ATR:   {[f'{x:.2f}' for x in list(atr)[-5:]]}")

# 对于多返回值指标，比如KDJ
kdj_result = tav.KDJ(high, low, close, 9, 3, 3)
k_line = kdj_result[0]
d_line = kdj_result[1]
j_line = kdj_result[2]
print(f"K-line: {[f'{x:.2f}' for x in list(k_line)[-5:]]}")
```

缠论诊断日志默认使用主机时区。应用可调用 `banta.SetDisplayLocation` 指定展示时区。
K 线时间和会话锚点使用 Unix 毫秒。

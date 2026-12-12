package market

import "errors"

// ErrUnsupported 标的类型不支持(如 A 股指数无个股资金流)。
var ErrUnsupported = errors.New("market: 不支持该标的类型")

// ErrBreadthIncomplete 全市场广度分页拉取失败过多,统计不可用。
var ErrBreadthIncomplete = errors.New("market: 广度数据分页不完整")

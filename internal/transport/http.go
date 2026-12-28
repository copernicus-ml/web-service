package transport

import (
	"errors"
	"net/http"

	"github.com/copernicus-ml/web-service/internal/utils"
	"github.com/gin-gonic/gin"
)

func SetupDataRoutes(
	router *gin.Engine,
	stockHandler *StockHandler,
	marketHandler *MarketHandler,
	authMiddleware *AuthMiddleware) {
	storeGroup := router.Group("/data", authMiddleware.SessionAuthMiddleware())

	// /data/stock endpoints
	{
		stockGroup := storeGroup.Group("/stock")
		// get stock list
		stockGroup.GET("/list", func(c *gin.Context) {
			stockList := stockHandler.GetStockList()
			OK(c, stockList)
		})
		// get stock infomation
		stockGroup.GET("/info/:symbol", func(c *gin.Context) {
			symbol := c.Param("symbol")
			stockInfo, err := stockHandler.GetStockInfo(c.Request.Context(), symbol)
			if err != nil {
				Fail(c, http.StatusNotFound, err.Error())
				return
			}
			OK(c, stockInfo)
		})
		// get stock prices data
		stockGroup.GET("/:symbol", func(c *gin.Context) {
			symbol := c.Param("symbol")
			if err := stockHandler.ValidateSymbol(symbol); err != nil {
				Fail(c, http.StatusNotFound, err.Error())
				return
			}
			window := c.Query("window")
			if err := stockHandler.ValidateWindow(window); err != nil {
				Fail(c, http.StatusBadRequest, err.Error())
				return
			}
			stockPrices, err := stockHandler.GetStockPrices(c.Request.Context(), symbol, window)
			if err != nil {
				Fail(c, http.StatusInternalServerError, err.Error())
				return
			}
			OK(c, stockPrices)
		})
	}

	// /data/stocks endpoints
	{
		stocksGroup := storeGroup.Group("/stocks")
		// get stocks pct changes (this will be used in the watch list in the future)
		// so keep it here temporarily
		stocksGroup.GET("/changes", func(c *gin.Context) {
			symbolsStr := c.Query("symbols")
			parsedSymbols := utils.ParseSymbols(symbolsStr)
			if len(parsedSymbols) == 0 {
				Fail(c, http.StatusBadRequest, "invalid symbols")
				return
			}
			pctChanges, err := stockHandler.GetStocksPctChanges(c.Request.Context(), parsedSymbols)
			if err != nil {
				Fail(c, http.StatusInternalServerError, err.Error())
				return
			}
			OK(c, pctChanges)
		})
	}

	// /data/features endpoints
	{
		featuresGroup := storeGroup.Group("/features")
		// get stock features data
		featuresGroup.GET("/:symbol", func(c *gin.Context) {
			symbol := c.Param("symbol")
			if err := stockHandler.ValidateSymbol(symbol); err != nil {
				Fail(c, http.StatusNotFound, err.Error())
				return
			}
			featureGroup := c.Query("group")
			if err := stockHandler.ValidateFeatureGroup(featureGroup); err != nil {
				Fail(c, http.StatusBadRequest, err.Error())
				return
			}
			window := c.Query("window")
			if err := stockHandler.ValidateWindow(window); err != nil {
				Fail(c, http.StatusBadRequest, err.Error())
				return
			}
			stockFeatures, err := stockHandler.GetStockFeatures(
				c.Request.Context(), symbol, featureGroup, window)
			if err != nil {
				Fail(c, http.StatusInternalServerError, err.Error())
				return
			}
			OK(c, stockFeatures)
		})
	}

	// /data/market endpoints
	{
		marketGroup := storeGroup.Group("/market")

		// get day trending stocks
		marketGroup.GET("/trending", func(c *gin.Context) {
			trendingStocks, err := stockHandler.GetDayTrendingStocks(c.Request.Context())
			if err != nil {
				Fail(c, http.StatusInternalServerError, "failed to get day trending list")
				return
			}
			OK(c, trendingStocks)
		})

		marketGroup.GET("/ranks/subindustry", func(c *gin.Context) {
			method := c.Query("method")
			rankkey := c.Query("rankkey")
			response, err := marketHandler.GetRankBySubIndustry(
				c.Request.Context(), rankkey, method)
			if err != nil {
				if errors.Is(err, ErrorInvalidQuery) {
					Fail(c, http.StatusBadRequest, err.Error())
					return
				}
				Fail(c, http.StatusInternalServerError, err.Error())
				return
			}
			OK(c, response)
		})

		marketGroup.GET("/ranks/stocks", func(c *gin.Context) {
			method := c.Query("method")
			rankkey := c.Query("rankkey")
			response, err := marketHandler.GetStockRanks(
				c.Request.Context(), rankkey, method)
			if err != nil {
				if errors.Is(err, ErrorInvalidQuery) {
					Fail(c, http.StatusBadRequest, err.Error())
					return
				}
				Fail(c, http.StatusInternalServerError, err.Error())
				return
			}
			OK(c, response)
		})
	}
}

func SetupModelRoutes(
	router *gin.Engine, modelHandler *ModelHandler, authMiddleware *AuthMiddleware) {
	modelGroup := router.Group("/model", authMiddleware.SessionAuthMiddleware())

	// model/info
	modelGroup.GET("/info", func(c *gin.Context) {
		modelType := c.Query("type")
		if err := ValidateModelType(modelType); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response, err := modelHandler.GetModelInfo(c.Request.Context(), modelType)
		if err != nil {
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, response)
	})

	// model/report
	modelGroup.GET("/report", func(c *gin.Context) {
		modelType := c.Query("type")
		if err := ValidateModelType(modelType); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response, err := modelHandler.GetBacktestReport(c.Request.Context(), modelType)
		if err != nil {
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, response)
	})

	// model/trades
	modelGroup.GET("/trades", func(c *gin.Context) {
		modelType := c.Query("type")
		window := c.Query("window")
		if err := ValidateTradeRecordWindow(window); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		if err := ValidateModelType(modelType); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response, err := modelHandler.GetTradeHistory(c.Request.Context(), modelType, window)
		if err != nil {
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, response)
	})

	// model/metrics
	modelGroup.GET("/metrics", func(c *gin.Context) {
		modelType := c.Query("type")
		if err := ValidateModelType(modelType); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response, err := modelHandler.GetSignalMetrics(c.Request.Context(), modelType)
		if err != nil {
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, response)
	})

	// model/predictions
	modelGroup.GET("/predictions", func(c *gin.Context) {
		modelType := c.Query("type")
		if err := ValidateModelType(modelType); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response, err := modelHandler.GetPredictions(c.Request.Context(), modelType)
		if err != nil {
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, response)
	})
}

func SetupUserRoutes(router *gin.Engine, userHandler *UserHandler, authMiddleware *AuthMiddleware) {
	userGroup := router.Group("/user", authMiddleware.SessionAuthMiddleware())

	// GET /user/watchlist
	// get user's watchlist
	userGroup.GET("/watchlist", func(c *gin.Context) {
		userID, exists := c.Get(contextUserIDKey)
		if !exists {
			Fail(c, http.StatusUnauthorized, "invalid user id")
			return
		}
		response, err := userHandler.GetUserWatchlist(c.Request.Context(), userID.(string))
		if err != nil {
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, response)
	})

	// POST /user/watchlist
	// add one symbol to user's watchlist
	type AddToWatchlistInput struct {
		Symbol string `json:"symbol" binding:"required"`
	}
	userGroup.POST("/watchlist", func(c *gin.Context) {
		userID, exists := c.Get(contextUserIDKey)
		if !exists {
			Fail(c, http.StatusUnauthorized, "invalid user id")
			return
		}
		var input AddToWatchlistInput
		if err := c.ShouldBindJSON(&input); err != nil {
			Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		err := userHandler.AddSymbolToWatchlist(
			c.Request.Context(), userID.(string), input.Symbol)
		if err != nil {
			if errors.Is(err, ErrorInvalidParam) {
				Fail(c, http.StatusUnprocessableEntity, err.Error())
				return
			}
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, "add success")
	})

	// DELETE /user/watchlist
	userGroup.DELETE("/watchlist", func(c *gin.Context) {
		userID, exists := c.Get(contextUserIDKey)
		if !exists {
			Fail(c, http.StatusUnauthorized, "invalid user id")
			return
		}
		symbol := c.Query("symbol")
		err := userHandler.RemoveSymbolFromWatchlist(
			c.Request.Context(), userID.(string), symbol)
		if err != nil {
			if errors.Is(err, ErrorInvalidParam) {
				Fail(c, http.StatusUnprocessableEntity, err.Error())
				return
			}
			Fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		OK(c, "delete success")
	})

}

func SetupInternalRoutes(
	router *gin.Engine,
	stockHandler *StockHandler,
	modelHandler *ModelHandler,
	authMiddleware *AuthMiddleware,
) {
	internalGroup := router.Group("/internal", authMiddleware.InternalServiceMiddleware())
	internalGroup.GET("/reset-cache", func(c *gin.Context) {
		stockMessage := stockHandler.InvalidateCache()
		modelMessage := modelHandler.InvalidateCache()
		OK(c, stockMessage.Message+modelMessage.Message)
	})
}

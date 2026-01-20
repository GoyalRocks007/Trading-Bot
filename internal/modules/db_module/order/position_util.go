package order

import (
	"fmt"
	"strings"
	"trading-bot/internal/models"
	"trading-bot/internal/modules/utils"
	"trading-bot/logger"

	"go.uber.org/zap"
)

func SendPnLReport() {
	today, _ := utils.GetCurrentLocalTime()
	dateStr := today.Format(utils.DDMMYYYYSlashLayout)
	SendPnLReportForADate(dateStr)
}

func SendPnLReportForADate(date string) {
	orderCore := orderCoreInstance
	rows, total, err := CalculatePnLForADate(orderCore, date)
	emailBody := ""
	if err != nil {
		logger.Log.Error("Error calculating PnL for the day", zap.Error(err))
		emailBody = fmt.Sprintf("Error Fetching positions for the day %s", err.Error())
		return
	}
	if len(rows) == 0 {
		logger.Log.Info("No positions found for the day")
		emailBody = "No positions for the day"
		return
	}

	emailBody = BuildPnLEmailTable(rows, total)
	utils.SendEvent(&utils.NotificationEvent{
		Subject:   "Daily P&L Report",
		Body:      emailBody,
		To:        "uddyan.goyal@gmail.com",
		EmailType: utils.HTML,
	})
}

func CalculatePnLForADate(orderCore IOrderCore, date string) ([]*models.PositionPdfRow, float64, error) {
	positions, err := orderCore.GetAllPositionsForADate(date)
	if err != nil {
		logger.Log.Error("Error getting positions for the day", zap.Error(err))
		return nil, 0.0, err
	}
	ans := make([]*models.PositionPdfRow, 0, len(positions))
	total := 0.0
	for _, pos := range positions {
		pnl := 0.0
		switch pos.Side {
		case models.Buy:
			if pos.Exit == 0 {
				pnl = 0
			} else {
				pnl = (float64(pos.Qty) * (pos.Exit - pos.Entry))
			}
		case models.Sell:
			if pos.Exit == 0 {
				pnl = 0
			} else {
				pnl = (float64(pos.Qty) * (pos.Entry - pos.Exit))
			}
		}
		ans = append(ans, &models.PositionPdfRow{
			Symbol: pos.Symbol,
			Side:   pos.Side,
			Qty:    pos.Qty,
			Entry:  pos.Entry,
			Exit:   pos.Exit,
			PnL:    pnl,
		})
		total += pnl
	}

	return ans, total, nil
}

func BuildPnLEmailTable(rows []*models.PositionPdfRow, total float64) string {
	var sb strings.Builder

	sb.WriteString(`
		<html>
		<body>
		<h3>Daily P&L Report</h3>
		<table border="1" cellpadding="6" cellspacing="0" style="border-collapse:collapse;">
			<tr>
				<th>Symbol</th>
				<th>Side</th>
				<th>Qty</th>
				<th>Entry</th>
				<th>Exit</th>
				<th>P&L</th>
			</tr>
	`)

	for _, r := range rows {
		color := "black"
		if r.PnL < 0 {
			color = "red"
		} else if r.PnL > 0 {
			color = "green"
		}

		sb.WriteString(fmt.Sprintf(`
			<tr>
				<td>%s</td>
				<td>%s</td>
				<td>%d</td>
				<td>%.2f</td>
				<td>%.2f</td>
				<td style="color:%s;">%.2f</td>
			</tr>
		`, r.Symbol, r.Side, r.Qty, r.Entry, r.Exit, color, r.PnL))
	}

	sb.WriteString(fmt.Sprintf(`
		<tr>
			<td colspan="5"><b>Total</b></td>
			<td><b>%.2f</b></td>
		</tr>
	`, total))

	sb.WriteString(`
		</table>
		</body>
		</html>
	`)

	return sb.String()
}

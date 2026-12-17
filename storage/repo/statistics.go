package repo

import "bw-erp/models"

type StatisticsI interface {
	GetWorkVolume(companyID string) ([]models.WorkVolume, error)
	GetServicePaymentStatistics(entity models.GetServicePaymentStatisticsRequest) ([]models.ServicePaymentStatistics, error)
	GetStatusMetrics(companyID string, status int, days int) ([]models.StatusMetricsDay, error)
	GetPeriodReport(companyID, from, to, prevFrom, prevTo string, tolerance int) (models.PeriodReport, error)
}

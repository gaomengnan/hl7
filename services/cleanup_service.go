package services

import (
	"fmt"
	"pkg/core/database"
	"pkg/core/log"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CleanupService struct{}

func NewCleanupService() *CleanupService {
	return &CleanupService{}
}

// CleanupKmModelData 清理KmModel数据
func (s *CleanupService) CleanupKmModelData() error {
	// 默认配置
	retentionDays := 2 // 默认保留2天
	batchSize := 1000  // 默认每批删除1000条

	// 从jobs配置中查找data_cleanup任务的配置
	if jobConfig := GetJobConfig(JobTypeDataCleanup); jobConfig != nil {
		// 查找retention_days配置
		if days, ok := jobConfig["retention_days"].(int); ok {
			retentionDays = days
		}
		// 查找batch_size配置
		if size, ok := jobConfig["batch_size"].(int); ok {
			batchSize = size
		}
	}

	// 计算截止日期
	cutoffDate := time.Now().AddDate(0, 0, -retentionDays).Format("2006-01-02")

	log.Logger.Info("开始执行KmModel数据清理任务",
		zap.Int("保留天数", retentionDays),
		zap.String("截止日期", cutoffDate),
		zap.Int("批次大小", batchSize))

	db := database.Mysql.GetDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// 统计需要删除的数据总数
		var totalCount int64
		err := tx.Table("l_kmcms_report").
			Where("report_date < ?", cutoffDate).
			Count(&totalCount).Error
		if err != nil {
			return fmt.Errorf("统计待删除数据失败: %w", err)
		}

		if totalCount == 0 {
			log.Logger.Info("没有需要清理的KmModel数据")
			return nil
		}

		log.Logger.Info("发现需要清理的KmModel数据",
			zap.Int64("总条数", totalCount))

		// 分批删除数据
		deletedTotal := int64(0)
		batchCount := 0

		for deletedTotal < totalCount {
			// 查询一批需要删除的ID
			var ids []uint
			err := tx.Table("l_kmcms_report").
				Select("id").
				Where("report_date < ?", cutoffDate).
				Limit(batchSize).
				Pluck("id", &ids).Error
			if err != nil {
				return fmt.Errorf("查询待删除ID失败: %w", err)
			}

			if len(ids) == 0 {
				break // 没有更多数据可删除
			}

			// 删除这批数据
			result := tx.Table("l_kmcms_report").Where("id IN ?", ids).Delete(nil)
			if result.Error != nil {
				return fmt.Errorf("批量删除数据失败: %w", result.Error)
			}

			deletedCount := result.RowsAffected
			deletedTotal += deletedCount
			batchCount++

			log.Logger.Info("已删除一批KmModel数据",
				zap.Int("批次", batchCount),
				zap.Int64("本批删除", deletedCount),
				zap.Int64("累计删除", deletedTotal),
				zap.Int64("总数", totalCount))

			// 如果删除的记录数小于批次大小，说明已经删除完了
			if deletedCount < int64(batchSize) {
				break
			}
		}

		log.Logger.Info("KmModel数据清理任务完成",
			zap.Int64("总删除条数", deletedTotal),
			zap.Int("总批次", batchCount))

		return nil
	})
}

// CleanupAllExpiredData 清理所有过期数据的入口方法
func (s *CleanupService) CleanupAllExpiredData() error {
	log.Logger.Info("开始执行定时数据清理任务")

	start := time.Now()
	defer func() {
		duration := time.Since(start)
		log.Logger.Info("定时数据清理任务执行完成",
			zap.Duration("耗时", duration))
	}()

	// 清理KmModel数据
	if err := s.CleanupKmModelData(); err != nil {
		log.Logger.Error("清理KmModel数据失败", zap.Error(err))
		return fmt.Errorf("清理KmModel数据失败: %w", err)
	}

	// 这里可以添加其他数据表的清理逻辑
	// if err := s.CleanupOtherData(); err != nil {
	//     log.Logger.Error("清理其他数据失败", zap.Error(err))
	//     return fmt.Errorf("清理其他数据失败: %w", err)
	// }

	return nil
}

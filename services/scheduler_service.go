package services

import (
	"fmt"
	"pkg/core/log"

	"github.com/robfig/cron/v3"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// JobConfig 定时任务配置
type JobConfig struct {
	Name     string `mapstructure:"name"`     // 任务名称
	Enabled  bool   `mapstructure:"enabled"`  // 是否启用
	Schedule string `mapstructure:"schedule"` // cron表达式
	Type     string `mapstructure:"type"`     // 任务类型
}

// JobHandler 任务处理器接口
type JobHandler interface {
	Execute() error
	GetName() string
}

type SchedulerService struct {
	cron           *cron.Cron
	cleanupService *CleanupService
	jobHandlers    map[string]JobHandler // 任务处理器映射
}

func NewSchedulerService() *SchedulerService {
	service := &SchedulerService{
		cron:           cron.New(cron.WithSeconds()),
		cleanupService: NewCleanupService(),
		jobHandlers:    make(map[string]JobHandler),
	}

	// 注册所有可用的任务处理器
	service.registerJobHandlers()
	return service
}

// registerJobHandlers 注册所有任务处理器
func (s *SchedulerService) registerJobHandlers() {
	// 注册数据清理任务处理器
	s.jobHandlers[JobTypeDataCleanup] = &DataCleanupJobHandler{
		cleanupService: s.cleanupService,
	}
}

// DataCleanupJobHandler 数据清理任务处理器
type DataCleanupJobHandler struct {
	cleanupService *CleanupService
}

func (h *DataCleanupJobHandler) Execute() error {
	log.Logger.Info("开始执行定时数据清理任务")
	return h.cleanupService.CleanupAllExpiredData()
}

func (h *DataCleanupJobHandler) GetName() string {
	return "数据清理任务"
}

// Start 启动定时任务调度器
func (s *SchedulerService) Start() error {
	// 获取所有作业配置
	jobConfigs := s.loadJobConfigs()

	addedJobs := 0
	for _, jobConfig := range jobConfigs {
		if !jobConfig.Enabled {
			log.Logger.Info("任务未启用，跳过", zap.String("job", jobConfig.Name))
			continue
		}

		// 查找对应的任务处理器
		handler, exists := s.jobHandlers[jobConfig.Type]
		if !exists {
			log.Logger.Warn("未找到任务处理器，跳过",
				zap.String("job", jobConfig.Name),
				zap.String("type", jobConfig.Type))
			continue
		}

		// 使用默认schedule如果未配置
		schedule := jobConfig.Schedule
		if schedule == "" {
			schedule = s.getDefaultSchedule(jobConfig.Type)
		}

		// 添加定时任务
		_, err := s.cron.AddFunc(schedule, func(h JobHandler, name string) func() {
			return func() {
				log.Logger.Info("开始执行定时任务", zap.String("job", name))
				if err := h.Execute(); err != nil {
					log.Logger.Error("定时任务执行失败",
						zap.String("job", name),
						zap.Error(err))
				} else {
					log.Logger.Info("定时任务执行完成", zap.String("job", name))
				}
			}
		}(handler, jobConfig.Name))

		if err != nil {
			log.Logger.Error("添加定时任务失败",
				zap.String("job", jobConfig.Name),
				zap.Error(err))
			continue
		}

		log.Logger.Info("定时任务已添加",
			zap.String("job", jobConfig.Name),
			zap.String("type", jobConfig.Type),
			zap.String("schedule", schedule))

		addedJobs++
	}

	if addedJobs > 0 {
		// 启动cron调度器
		s.cron.Start()
		log.Logger.Info("定时任务调度器已启动", zap.Int("jobs", addedJobs))
	} else {
		log.Logger.Info("没有启用的定时任务")
	}

	return nil
}

// loadJobConfigs 从配置文件加载任务配置
func (s *SchedulerService) loadJobConfigs() []JobConfig {
	var configs []JobConfig

	// 加载通用任务配置格式
	if viper.IsSet("settings.job.jobs") {
		if err := viper.UnmarshalKey("settings.job.jobs", &configs); err != nil {
			log.Logger.Error("加载任务配置失败", zap.Error(err))
			return []JobConfig{}
		}
	}

	return configs
}

// GetJobConfig 获取指定类型任务的完整配置
func GetJobConfig(jobType string) map[string]interface{} {
	if viper.IsSet("settings.job.jobs") {
		var jobs []map[string]interface{}
		if err := viper.UnmarshalKey("settings.job.jobs", &jobs); err == nil {
			for _, job := range jobs {
				if jType, ok := job["type"].(string); ok && jType == jobType {
					return job
				}
			}
		}
	}
	return nil
}

// getDefaultSchedule 获取任务类型的默认调度表达式
func (s *SchedulerService) getDefaultSchedule(jobType string) string {
	defaults := map[string]string{
		JobTypeDataCleanup:    "0 0 2 * * *",    // 每天凌晨2点
		// JobTypeSyncData:       "0 */30 * * * *", // 每30分钟
		// JobTypeGenerateReport: "0 0 8 * * *",    // 每天早上8点
	}

	if schedule, exists := defaults[jobType]; exists {
		return schedule
	}

	return "0 0 * * * *" // 默认每小时执行一次
}

// Stop 停止定时任务调度器
func (s *SchedulerService) Stop() {
	if s.cron != nil {
		s.cron.Stop()
		log.Logger.Info("定时任务调度器已停止")
	}
}

// RunCleanupNow 立即执行一次数据清理（用于测试）
func (s *SchedulerService) RunCleanupNow() error {
	return s.RunJobNow(JobTypeDataCleanup)
}

// RunJobNow 立即执行指定类型的任务（用于测试）
func (s *SchedulerService) RunJobNow(jobType string) error {
	handler, exists := s.jobHandlers[jobType]
	if !exists {
		return fmt.Errorf("未找到任务处理器: %s", jobType)
	}

	log.Logger.Info("手动执行任务", zap.String("type", jobType))
	return handler.Execute()
}

// AddJobHandler 动态添加任务处理器
func (s *SchedulerService) AddJobHandler(jobType string, handler JobHandler) {
	s.jobHandlers[jobType] = handler
	log.Logger.Info("已注册任务处理器",
		zap.String("type", jobType),
		zap.String("name", handler.GetName()))
}

package app

import (
	
		taskManagerServicePb "github.com/paintmeyellow/taskmanager/pkg/task-manager-service"
		taskManagerServiceImpl "github.com/paintmeyellow/taskmanager/internal/app/task-manager-service"
		"github.com/paintmeyellow/taskmanager/internal/repository"
)

func (app *App) RegisterServices() error {
		_ = repository.NewHealthRepository(app.pg.Connection())
	
		taskManagerServiceSvcImpl := taskManagerServiceImpl.NewTaskManagerService()
		taskManagerServiceSvcDesc := taskManagerServiceSvcImpl.GetDescription()
		app.grpcSrv.Register(taskManagerServiceSvcDesc)
		app.gwSrv.RegisterSwagger("task-manager-service", taskManagerServiceSvcDesc.SwaggerDef())
		app.gwSrv.RegisterHandler(taskManagerServicePb.RegisterTaskManagerServiceHandlerFromEndpoint)
	return nil
}

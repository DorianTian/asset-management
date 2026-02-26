package service

import (
	"encoding/json"
	"fmt"

	"asset-management-platform/backend/internal/dao"
	"asset-management-platform/backend/internal/model"

	"github.com/google/uuid"
)

type ConnectorService struct {
	dao       *dao.Dao
	entitySvc *EntityService
	tagSvc    *TagService
	catSvc    *CategoryService
}

func NewConnectorService(d *dao.Dao, entitySvc *EntityService, tagSvc *TagService, catSvc *CategoryService) *ConnectorService {
	return &ConnectorService{
		dao:       d,
		entitySvc: entitySvc,
		tagSvc:    tagSvc,
		catSvc:    catSvc,
	}
}

type MockResult struct {
	Services  int `json:"services"`
	Databases int `json:"databases"`
	Tables    int `json:"tables"`
	Tags      int `json:"tags"`
	Lineages  int `json:"lineages"`
}

func (s *ConnectorService) RunMock() (*MockResult, error) {
	result := &MockResult{}

	// 1. Create tags
	tags := []struct {
		fqn, name, parentFQN, description string
	}{
		{"Classification", "Classification", "", "Root classification"},
		{"Classification.Sensitive", "Sensitive", "Classification", "Sensitive data classification"},
		{"Classification.Sensitive.PII", "PII", "Classification.Sensitive", "Personally Identifiable Information"},
		{"Classification.Sensitive.Financial", "Financial", "Classification.Sensitive", "Financial sensitive data"},
		{"Classification.DataQuality", "DataQuality", "Classification", "Data quality tags"},
		{"Classification.DataQuality.Verified", "Verified", "Classification.DataQuality", "Verified data"},
		{"Classification.DataQuality.Unverified", "Unverified", "Classification.DataQuality", "Unverified data"},
	}

	for _, t := range tags {
		tag := &model.Tag{FQN: t.fqn, Name: t.name}
		if t.description != "" {
			desc := t.description
			tag.Description = &desc
		}
		if t.parentFQN != "" {
			h := model.HashFQN(t.parentFQN)
			tag.ParentFQNHash = &h
		}
		if err := s.tagSvc.Create(tag); err == nil {
			result.Tags++
		}
	}

	// 2. Create categories
	categories := []struct {
		fqn, name, categoryType, parentFQN string
	}{
		{"asset.database", "数据库", "asset", ""},
		{"asset.database.mysql", "MySQL", "asset", "asset.database"},
		{"asset.database.postgresql", "PostgreSQL", "asset", "asset.database"},
		{"business.ecommerce", "电商业务", "business", ""},
		{"business.ecommerce.order", "订单域", "business", "business.ecommerce"},
		{"business.ecommerce.user", "用户域", "business", "business.ecommerce"},
	}

	for _, c := range categories {
		cat := &model.Category{FQN: c.fqn, Name: c.name, CategoryType: c.categoryType}
		if c.parentFQN != "" {
			h := model.HashFQN(c.parentFQN)
			cat.ParentFQNHash = &h
		}
		s.catSvc.Create(cat)
	}

	// 3. Create database services
	services := []struct {
		fqn, name, displayName string
		json                   model.JSONMap
	}{
		{"mysql_prod", "mysql_prod", "MySQL Production", model.JSONMap{"service_type": "MySQL", "connection": map[string]interface{}{"host": "localhost", "port": 3306}}},
		{"pg_analytics", "pg_analytics", "PostgreSQL Analytics", model.JSONMap{"service_type": "PostgreSQL", "connection": map[string]interface{}{"host": "localhost", "port": 5432}}},
	}

	for _, svc := range services {
		dn := svc.displayName
		e := &model.Entity{FQN: svc.fqn, EntityType: "databaseService", Name: svc.name, DisplayName: &dn, JSON: svc.json}
		if err := s.entitySvc.Create(e); err == nil {
			result.Services++
		}
	}

	// 4. Create databases
	databases := []struct{ fqn, name, displayName string }{
		{"mysql_prod.db_order", "db_order", "订单库"},
		{"mysql_prod.db_user", "db_user", "用户库"},
		{"pg_analytics.db_analytics", "db_analytics", "分析库"},
		{"pg_analytics.db_report", "db_report", "报表库"},
	}

	for _, db := range databases {
		dn := db.displayName
		e := &model.Entity{FQN: db.fqn, EntityType: "database", Name: db.name, DisplayName: &dn}
		if err := s.entitySvc.Create(e); err == nil {
			result.Databases++
		}
	}

	// 5. Create tables
	type tableSpec struct {
		fqn, name, displayName, owner string
		columns                       []map[string]interface{}
		tagFQNs                       []string
		catFQN                        string
	}

	tables := []tableSpec{
		{fqn: "mysql_prod.db_order.t_order", name: "t_order", displayName: "订单表", owner: "张三",
			columns: []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "description": "主键"},
				{"name": "order_no", "type": "VARCHAR(64)", "description": "订单号"},
				{"name": "user_id", "type": "BIGINT", "description": "用户ID"},
				{"name": "amount", "type": "DECIMAL(10,2)", "description": "订单金额"},
				{"name": "status", "type": "TINYINT", "description": "订单状态"},
				{"name": "created_at", "type": "DATETIME", "description": "创建时间"},
			},
			tagFQNs: []string{"Classification.Sensitive.Financial"}, catFQN: "business.ecommerce.order"},
		{fqn: "mysql_prod.db_order.t_order_item", name: "t_order_item", displayName: "订单明细表", owner: "张三",
			columns: []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "description": "主键"},
				{"name": "order_id", "type": "BIGINT", "description": "订单ID"},
				{"name": "product_id", "type": "BIGINT", "description": "商品ID"},
				{"name": "quantity", "type": "INT", "description": "数量"},
				{"name": "price", "type": "DECIMAL(10,2)", "description": "单价"},
			},
			tagFQNs: []string{"Classification.Sensitive.Financial"}, catFQN: "business.ecommerce.order"},
		{fqn: "mysql_prod.db_user.t_user", name: "t_user", displayName: "用户表", owner: "李四",
			columns: []map[string]interface{}{
				{"name": "id", "type": "BIGINT", "description": "主键"},
				{"name": "username", "type": "VARCHAR(64)", "description": "用户名"},
				{"name": "email", "type": "VARCHAR(128)", "description": "邮箱"},
				{"name": "phone", "type": "VARCHAR(20)", "description": "手机号"},
				{"name": "created_at", "type": "DATETIME", "description": "注册时间"},
			},
			tagFQNs: []string{"Classification.Sensitive.PII", "Classification.DataQuality.Verified"}, catFQN: "business.ecommerce.user"},
		{fqn: "mysql_prod.db_user.t_user_profile", name: "t_user_profile", displayName: "用户画像表", owner: "李四",
			columns: []map[string]interface{}{
				{"name": "user_id", "type": "BIGINT", "description": "用户ID"},
				{"name": "age", "type": "INT", "description": "年龄"},
				{"name": "gender", "type": "TINYINT", "description": "性别"},
				{"name": "city", "type": "VARCHAR(64)", "description": "城市"},
				{"name": "level", "type": "INT", "description": "用户等级"},
			},
			tagFQNs: []string{"Classification.Sensitive.PII"}, catFQN: "business.ecommerce.user"},
		{fqn: "pg_analytics.db_analytics.t_order_summary", name: "t_order_summary", displayName: "订单汇总表", owner: "王五",
			columns: []map[string]interface{}{
				{"name": "date", "type": "DATE", "description": "日期"},
				{"name": "total_orders", "type": "INT", "description": "订单总数"},
				{"name": "total_amount", "type": "DECIMAL(12,2)", "description": "总金额"},
				{"name": "avg_amount", "type": "DECIMAL(10,2)", "description": "平均金额"},
			},
			tagFQNs: []string{"Classification.DataQuality.Verified"}, catFQN: "business.ecommerce.order"},
		{fqn: "pg_analytics.db_analytics.t_user_behavior", name: "t_user_behavior", displayName: "用户行为分析表", owner: "王五",
			columns: []map[string]interface{}{
				{"name": "user_id", "type": "BIGINT", "description": "用户ID"},
				{"name": "action_type", "type": "VARCHAR(32)", "description": "行为类型"},
				{"name": "action_count", "type": "INT", "description": "行为次数"},
				{"name": "last_action_time", "type": "TIMESTAMP", "description": "最后行为时间"},
			},
			tagFQNs: []string{"Classification.DataQuality.Unverified"}, catFQN: "business.ecommerce.user"},
		{fqn: "pg_analytics.db_report.t_daily_report", name: "t_daily_report", displayName: "日报表", owner: "赵六",
			columns: []map[string]interface{}{
				{"name": "report_date", "type": "DATE", "description": "报表日期"},
				{"name": "metric_name", "type": "VARCHAR(64)", "description": "指标名称"},
				{"name": "metric_value", "type": "DECIMAL(12,4)", "description": "指标值"},
				{"name": "dimension", "type": "VARCHAR(64)", "description": "维度"},
			},
			tagFQNs: []string{"Classification.DataQuality.Verified"}},
		{fqn: "pg_analytics.db_report.t_funnel_analysis", name: "t_funnel_analysis", displayName: "漏斗分析表", owner: "赵六",
			columns: []map[string]interface{}{
				{"name": "funnel_id", "type": "BIGINT", "description": "漏斗ID"},
				{"name": "step_name", "type": "VARCHAR(64)", "description": "步骤名称"},
				{"name": "step_order", "type": "INT", "description": "步骤顺序"},
				{"name": "user_count", "type": "INT", "description": "用户数"},
				{"name": "conversion_rate", "type": "DECIMAL(5,4)", "description": "转化率"},
			}},
	}

	tableIDs := map[string]string{}
	for _, t := range tables {
		colJSON, _ := json.Marshal(t.columns)
		var cols []interface{}
		json.Unmarshal(colJSON, &cols)

		owner := t.owner
		dn := t.displayName
		e := &model.Entity{
			FQN: t.fqn, EntityType: "table", Name: t.name,
			DisplayName: &dn, Owner: &owner,
			JSON: model.JSONMap{"columns": cols},
		}
		if err := s.entitySvc.Create(e); err != nil {
			continue
		}
		tableIDs[t.fqn] = e.ID
		result.Tables++

		for _, tagFQN := range t.tagFQNs {
			s.tagSvc.AddUsage(model.HashFQN(tagFQN), model.HashFQN(t.fqn), "Manual", "Confirmed", nil)
		}
		if t.catFQN != "" {
			s.catSvc.AddUsage(model.HashFQN(t.catFQN), model.HashFQN(t.fqn))
		}
	}

	// 6. Create lineage relationships (UPSTREAM: from -> to means "from is upstream of to")
	lineages := [][2]string{
		{"mysql_prod.db_order.t_order", "pg_analytics.db_analytics.t_order_summary"},
		{"mysql_prod.db_order.t_order_item", "pg_analytics.db_analytics.t_order_summary"},
		{"mysql_prod.db_user.t_user", "pg_analytics.db_analytics.t_user_behavior"},
		{"mysql_prod.db_user.t_user_profile", "pg_analytics.db_analytics.t_user_behavior"},
		{"pg_analytics.db_analytics.t_order_summary", "pg_analytics.db_report.t_daily_report"},
		{"pg_analytics.db_analytics.t_user_behavior", "pg_analytics.db_report.t_daily_report"},
		{"pg_analytics.db_analytics.t_user_behavior", "pg_analytics.db_report.t_funnel_analysis"},
	}

	for _, l := range lineages {
		fromID, okF := tableIDs[l[0]]
		toID, okT := tableIDs[l[1]]
		if !okF || !okT {
			continue
		}
		rel := &model.EntityRelationship{
			ID: uuid.New().String(), FromID: fromID, FromEntityType: "table",
			ToID: toID, ToEntityType: "table", Relation: "UPSTREAM",
			JSON: model.JSONMap{"description": fmt.Sprintf("%s -> %s", l[0], l[1])},
		}
		if err := s.dao.Relation.Create(rel); err == nil {
			result.Lineages++
		}
	}

	return result, nil
}

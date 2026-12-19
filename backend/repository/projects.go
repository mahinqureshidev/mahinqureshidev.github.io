package repository

import "portfolio/models"

func ProjectCategories() []models.Category {
	return []models.Category{
		{ID: "all", Label: "All"},
		{ID: "backend", Label: "Backend"},
		{ID: "project", Label: "Project"},
		{ID: "automation", Label: "Automation"},
	}
}

func Projects() []models.Project {
	return []models.Project{
		{
			ID: "sports-apis",
			Title: "Sports REST API Development",
			Category: "backend",
			Type: "Professional work · Backend",
			Tags: []string{"Golang", "REST APIs", "MySQL", "SQL Server"},
			Description: "Designing and maintaining scalable backend applications and high-performance sports APIs, with a focus on database performance, reliability and testing.",
			Image: "images/sports-apis.webp",
			Details: []string{
				"Develop and maintain Golang backend applications and RESTful sports APIs.",
				"Optimize SQL queries and backend processes.",
				"Test, debug and analyze API performance using Postman and SQL tools.",
				"Contribute to backend architecture and database design discussions.",
			},
			Metric: "Go",
			MetricLabel: "backend services",
			Note: "Professional work at Evozone Technolabs. Illustration, not a product screenshot.",
		},
		{
			ID: "employee-management",
			Title: "Employee Management System",
			Category: "project",
			Type: "Featured project",
			Tags: []string{"Django", "DRF", "MySQL", "WebSocket", "Stripe"},
			Description: "A secure employee management platform covering payroll, attendance, leave, employee records, real-time notifications and payment integration.",
			Image: "images/employee-management.webp",
			Details: []string{
				"Developed the employee management platform with secure authentication.",
				"Implemented payroll, attendance, leave and employee record modules.",
				"Integrated real-time notifications using WebSockets.",
				"Developed REST APIs for frontend and third-party integrations.",
				"Integrated Stripe payment solutions.",
			},
			Metric: "DRF",
			MetricLabel: "full backend platform",
			Note: "Project documented in the resume. Illustration, not a product screenshot.",
			GitHub: "https://github.com/mahinqureshidev/Employee_Management_System",
		},
		{
			ID: "automation",
			Title: "AI & IoT Backend Automation",
			Category: "automation",
			Type: "Professional work · Automation",
			Tags: []string{"Python", "Django", "REST APIs", "SQL"},
			Description: "Backend and automation solutions for database-driven AI and IoT applications, including integration APIs and data processing pipelines.",
			Image: "images/automation.webp",
			Details: []string{
				"Developed Python and Django backend applications and automation solutions.",
				"Built database-driven systems for AI and IoT applications.",
				"Designed and maintained REST APIs for integrations and business processes.",
				"Implemented data validation, transformation and processing pipelines.",
			},
			Metric: "Python",
			MetricLabel: "automation & data",
			Note: "Professional work at PADMANABH Innovations. Illustration, not a product screenshot.",
		},
	}
}

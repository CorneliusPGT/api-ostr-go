package model

import "errors"

var (
	ErrInvalidName     = errors.New("Некорректное название подразделения")
	ErrInvalidFullName = errors.New("Некорректное имя сотрудника")
	ErrInvalidPosition = errors.New("Некорректная должность")
	ErrInvalidString   = errors.New("Некорректное строковое значение")
	ErrDuplicateName = errors.New("Подразделение с таким названием уже существует у этого родителя")
	ErrSelfParent       = errors.New("Нельзя назначить подразделение родителем самого себя")
	ErrWouldCreateCycle = errors.New("Операция создаст цикл в структуре подразделений")
	ErrDepartmentNotFound = errors.New("Подразделение не найдено")
	ErrEmployeeNotFound   = errors.New("Сотрудник не найден")
	ErrReassignTargetRequired = errors.New("Необходимо указать reassign_to_department_id при mode=reassign")
	ErrReassignTargetNotFound = errors.New("Целевое подразделение для перевода сотрудников не найдено")
	ErrBadRequest = errors.New("Некорректный запрос")
	ErrConflict   = errors.New("Конфликт")
)

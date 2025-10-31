IF EXISTS (SELECT 1 FROM sys.tables WHERE name = N'todos')
BEGIN
DROP TABLE [todos];
END

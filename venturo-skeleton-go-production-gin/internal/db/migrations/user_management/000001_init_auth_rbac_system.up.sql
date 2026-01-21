-- ========================================
-- Authentication & RBAC System
-- Complete setup for users, roles, permissions, and email verification
-- ========================================

-- Create roles table first (needed for users foreign key)
CREATE TABLE roles (
    id CHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_roles_name (name),
    INDEX idx_roles_is_active (is_active),
    INDEX idx_roles_deleted_at (deleted_at)
);

-- Create users table
CREATE TABLE users (
    id CHAR(36) NOT NULL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    role_id CHAR(36) NULL,
    is_active BOOLEAN DEFAULT TRUE,
    email_verified BOOLEAN DEFAULT FALSE,
    email_verified_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_users_email (email),
    INDEX idx_users_is_active (is_active),
    INDEX idx_users_email_verified (email_verified),
    INDEX idx_users_deleted_at (deleted_at),
    INDEX idx_users_role_id (role_id),
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE SET NULL
);

-- Create email verification tokens table
CREATE TABLE email_verification_tokens (
    id CHAR(36) NOT NULL PRIMARY KEY,
    user_id CHAR(36) NOT NULL,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_email_verification_tokens_user_id (user_id),
    INDEX idx_email_verification_tokens_token (token),
    INDEX idx_email_verification_tokens_expires_at (expires_at),
    INDEX idx_email_verification_tokens_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create permissions table
CREATE TABLE permissions (
    id CHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_permissions_name (name),
    INDEX idx_permissions_resource (resource),
    INDEX idx_permissions_action (action),
    INDEX idx_permissions_deleted_at (deleted_at),
    UNIQUE KEY unique_resource_action (resource, action)
);

-- Create role_permissions junction table
CREATE TABLE role_permissions (
    id CHAR(36) NOT NULL PRIMARY KEY,
    role_id CHAR(36) NOT NULL,
    permission_id CHAR(36) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_role_permissions_role_id (role_id),
    INDEX idx_role_permissions_permission_id (permission_id),
    INDEX idx_role_permissions_deleted_at (deleted_at),
    UNIQUE KEY unique_role_permission (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

-- ========================================
-- Default Data
-- ========================================

-- Insert default roles
INSERT INTO roles (id, name, description, is_active) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'super_admin', 'Super Administrator with full access', TRUE),
('550e8400-e29b-41d4-a716-446655440002', 'admin', 'Administrator with limited access', TRUE),
('550e8400-e29b-41d4-a716-446655440003', 'user', 'Regular user with basic access', TRUE);

-- Insert default permissions
INSERT INTO permissions (id, name, resource, action, description) VALUES
-- User management permissions
('650e8400-e29b-41d4-a716-446655440001', 'users.create', 'users', 'create', 'Create new users'),
('650e8400-e29b-41d4-a716-446655440002', 'users.read', 'users', 'read', 'View users'),
('650e8400-e29b-41d4-a716-446655440003', 'users.update', 'users', 'update', 'Update users'),
('650e8400-e29b-41d4-a716-446655440004', 'users.delete', 'users', 'delete', 'Delete users'),
('650e8400-e29b-41d4-a716-446655440005', 'users.restore', 'users', 'restore', 'Restore deleted users'),

-- Role management permissions
('650e8400-e29b-41d4-a716-446655440006', 'roles.create', 'roles', 'create', 'Create new roles'),
('650e8400-e29b-41d4-a716-446655440007', 'roles.read', 'roles', 'read', 'View roles'),
('650e8400-e29b-41d4-a716-446655440008', 'roles.update', 'roles', 'update', 'Update roles'),
('650e8400-e29b-41d4-a716-446655440009', 'roles.delete', 'roles', 'delete', 'Delete roles'),

-- Permission management permissions
('650e8400-e29b-41d4-a716-446655440010', 'permissions.read', 'permissions', 'read', 'View permissions'),

-- Profile management permissions
('650e8400-e29b-41d4-a716-446655440011', 'profile.read', 'profile', 'read', 'View own profile'),
('650e8400-e29b-41d4-a716-446655440012', 'profile.update', 'profile', 'update', 'Update own profile');

-- Assign permissions to super_admin role (all permissions)
INSERT INTO role_permissions (id, role_id, permission_id) VALUES
('750e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440001'),
('750e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440002'),
('750e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440003'),
('750e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440004'),
('750e8400-e29b-41d4-a716-446655440005', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440005'),
('750e8400-e29b-41d4-a716-446655440006', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440006'),
('750e8400-e29b-41d4-a716-446655440007', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440007'),
('750e8400-e29b-41d4-a716-446655440008', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440008'),
('750e8400-e29b-41d4-a716-446655440009', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440009'),
('750e8400-e29b-41d4-a716-446655440010', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440010'),
('750e8400-e29b-41d4-a716-446655440011', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440011'),
('750e8400-e29b-41d4-a716-446655440012', '550e8400-e29b-41d4-a716-446655440001', '650e8400-e29b-41d4-a716-446655440012');

-- Assign permissions to admin role (user management + profile)
INSERT INTO role_permissions (id, role_id, permission_id) VALUES
('750e8400-e29b-41d4-a716-446655440013', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440001'),
('750e8400-e29b-41d4-a716-446655440014', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440002'),
('750e8400-e29b-41d4-a716-446655440015', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440003'),
('750e8400-e29b-41d4-a716-446655440016', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440004'),
('750e8400-e29b-41d4-a716-446655440017', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440007'),
('750e8400-e29b-41d4-a716-446655440018', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440010'),
('750e8400-e29b-41d4-a716-446655440019', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440011'),
('750e8400-e29b-41d4-a716-446655440020', '550e8400-e29b-41d4-a716-446655440002', '650e8400-e29b-41d4-a716-446655440012');

-- Assign permissions to user role (only profile management)
INSERT INTO role_permissions (id, role_id, permission_id) VALUES
('750e8400-e29b-41d4-a716-446655440021', '550e8400-e29b-41d4-a716-446655440003', '650e8400-e29b-41d4-a716-446655440011'),
('750e8400-e29b-41d4-a716-446655440022', '550e8400-e29b-41d4-a716-446655440003', '650e8400-e29b-41d4-a716-446655440012');
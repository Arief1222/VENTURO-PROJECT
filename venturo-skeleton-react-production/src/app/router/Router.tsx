// eslint-disable-next-line @typescript-eslint/ban-ts-comment
// @ts-ignore
import { lazy } from 'react';
import { Navigate, createBrowserRouter } from "react-router";
import Loadable from '@/shared/components/layouts/full/shared/loadable/Loadable';
import { AuthGuard } from '@/app/guards/AuthGuard';
import { GuestGuard } from '@/app/guards/GuestGuard';
import { PermissionGuard } from '@/app/guards/PermissionGuard';
import { PERMISSIONS } from '@/app/constants/permission';
import { ROUTES } from '../constants';
/* ***Layouts**** */
const FullLayout = Loadable(lazy(() => import('@/shared/components/layouts/full/FullLayout')));
const BlankLayout = Loadable(lazy(() => import('@/shared/components/layouts/blank/BlankLayout')));

// authentication
const Login = Loadable(lazy(() => import('@/features/auth/LoginPage')));
const Login2 = Loadable(lazy(() => import('@/features/auth/Login2Page')));
const Register = Loadable(lazy(() => import('@/features/auth/RegisterPage')));
const Register2 = Loadable(lazy(() => import('@/features/auth/Register2Page')));
const ForgotPassword = Loadable(lazy(() => import('@/features/auth/ForgotPasswordPage')));
const ForgotPassword2 = Loadable(
  lazy(() => import('@/features/auth/ForgotPassword2Page')),
);
const ResetPassword = Loadable(lazy(() => import('@/features/auth/ResetPasswordPage')));
const VerifyEmail = Loadable(lazy(() => import('@/features/auth/VerifyEmailPage')));
const TwoSteps = Loadable(lazy(() => import('@/features/auth/TwoStepsPage')));
const TwoSteps2 = Loadable(lazy(() => import('@/features/auth/TwoSteps2Page')));
const Maintainance = Loadable(lazy(() => import('@/features/auth/MaintainancePage')));


const SamplePage = Loadable(lazy(() => import('@/features/sample-page/pages/SamplePage')));
const UserPage = Loadable(lazy(() => import('@/features/user/UserPage')));
const RolePage = Loadable(lazy(() => import('@/features/role/RolePage')));
const ItemsPage = Loadable(lazy(() => import('@/features/items/ItemsPage')));
const SupplierPage = Loadable(lazy(() => import('@/features/supplier/SupplierPage')));
const WarehousePage = Loadable(lazy(() => import('@/features/warehouse/WarehousePage_tmp')));
const ReceivingPage = Loadable(lazy(() => import('@/features/receiving/ReceivingPage')));
const IssuingPage = Loadable(lazy(() => import('@/features/issuing/IssuingPage')));
const StockAdjustmentPage = Loadable(lazy(() => import('@/features/stock_adjustment/StockAdjustmentPage')));
const StockAdjustmentApprovalPage = Loadable(lazy(() => import('@/features/stock_adjustment/StockAdjustmentApprovalPage')));
const CheckoutPage = Loadable(lazy(() => import('@/features/checkout/CheckoutPage')));
const CashierPage = Loadable(lazy(() => import('@/features/cashier/CashierPage')));

// Error pages
const ForbiddenPage = Loadable(lazy(() => import('@/features/errors/403Page')));
const NotFoundPage = Loadable(lazy(() => import('@/features/errors/404Page')));

const Router = [
  // Error pages - must be first to prevent wildcard catching
  {
    path: ROUTES.ERROR.FORBIDDEN,
    element: <BlankLayout />,
    children: [
      { path: '', element: <ForbiddenPage /> },
    ],
  },
  {
    path: ROUTES.ERROR.NOT_FOUND,
    element: <BlankLayout />,
    children: [
      { path: '', element: <NotFoundPage /> },
    ],
  },
  // Guest routes - must be before AuthGuard to prevent redirect loop
  {
    path: ROUTES.ROOT,
    element: <GuestGuard><BlankLayout /></GuestGuard>,
    children: [
      { path: ROUTES.AUTH.LOGIN_1, element: <Login /> },
      { path: ROUTES.AUTH.LOGIN_2, element: <Login2 /> },
      { path: ROUTES.AUTH.REGISTER_1, element: <Register /> },
      { path: ROUTES.AUTH.REGISTER_2, element: <Register2 /> },
      { path: ROUTES.AUTH.FORGOT_PASSWORD_1, element: <ForgotPassword /> },
      { path: ROUTES.AUTH.FORGOT_PASSWORD_2, element: <ForgotPassword2 /> },
      { path: ROUTES.AUTH.RESET_PASSWORD_1, element: <ResetPassword /> },
      { path: ROUTES.AUTH.VERIFY_EMAIL, element: <VerifyEmail /> },
      { path: ROUTES.AUTH.TWO_STEPS_1, element: <TwoSteps /> },
      { path: ROUTES.AUTH.TWO_STEPS_2, element: <TwoSteps2 /> },
      { path: ROUTES.AUTH.MAINTENANCE, element: <Maintainance /> },
    ],
  },
  // Protected routes - requires authentication
  {
    path: ROUTES.ROOT,
    element: <AuthGuard><FullLayout /></AuthGuard>,
    children: [
      { index: true, element: <SamplePage /> },
      { path: 'sample-page', element: <SamplePage /> },
      {
        path: 'users',
        element: (
          <PermissionGuard permission={PERMISSIONS.USER_VIEW}>
            <UserPage />
          </PermissionGuard>
        )
      },
      {
        path: 'roles',
        element: (
          <PermissionGuard permission={PERMISSIONS.ROLE_VIEW}>
            <RolePage />
          </PermissionGuard>
        )
      },
      {
        path: 'items',
        element: (
          <PermissionGuard permission={PERMISSIONS.ITEMS_VIEW}>
            <ItemsPage />
          </PermissionGuard>
        )
      },
      {
        path: 'suppliers',
        element: (
          <PermissionGuard permission={PERMISSIONS.SUPPLIER_VIEW}>
            <SupplierPage />
          </PermissionGuard>
        )
      },
      {
        path: 'warehouse',
        element: (
          <PermissionGuard permission={PERMISSIONS.WAREHOUSE_VIEW}>
            <WarehousePage />
          </PermissionGuard>
        )
      },
      {
        path: 'receivings',
        element: (
          <PermissionGuard permission={PERMISSIONS.RECEIVINGS_VIEW}>
            <ReceivingPage />
          </PermissionGuard>
        )
      },
      {
      path: 'issuings',
        element: (
          <PermissionGuard permission={PERMISSIONS.ISSUINGS_VIEW}>
            <IssuingPage />
          </PermissionGuard>
        )
      },
      {
        path: 'stock-adjustments',
        element: (
          <PermissionGuard permission={PERMISSIONS.STOCK_ADJUSTMENTS_VIEW}> 
          <StockAdjustmentPage />
          </PermissionGuard>
        )
      },
      {
  path: 'stock-adjustments',
  element: (
    <PermissionGuard permission={PERMISSIONS.STOCK_ADJUSTMENTS_VIEW}>
      <StockAdjustmentPage />
    </PermissionGuard>
  ),
},
  {
    path: 'stock-adjustments/approval',
    element: (
      <PermissionGuard permission={PERMISSIONS.STOCK_ADJUSTMENTS_APPROVE}>
        <StockAdjustmentApprovalPage />
      </PermissionGuard>
    ),
  },
  {
    path: 'checkout',
    element: (
      <PermissionGuard permission={PERMISSIONS.CHECKOUT_VIEW}>
        <CheckoutPage />
      </PermissionGuard>
    ),
  },
  {
    path: 'cashier',
    element: (
      <PermissionGuard permission={PERMISSIONS.CASHIER_VIEW}>
        <CashierPage />
      </PermissionGuard>
    ),
  },
    ],
  },
  // Fallback route - catch all unmatched routes
  {
    path: '*',
    element: <Navigate to={ROUTES.ERROR.NOT_FOUND} replace />,
  },
];

const router = createBrowserRouter(Router)

export default router;

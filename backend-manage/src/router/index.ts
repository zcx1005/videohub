import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router';
import login from '@/view/login/login.vue';
import admin from '@/view/AdminApp.vue';
import dashboard from '@/view/dashboard/dashboard.vue';
import userlist from '@/view/userlist/userlist.vue';
import videolist from '@/view/videolist/videolist.vue';
import classlist from '@/view/classlist/classlist.vue';
import filelist from '@/view/filelist/filelist.vue';
import photolist from '@/view/photolist/photolist.vue';

const routes: Array<RouteRecordRaw> = [
	{ path: '/login', name: 'login', component: login },

	{ path: '/admin', name: 'admin', component: admin,
		children: [
			{ path: 'dashboard', name: 'dashboard', component: dashboard },
			{ path: 'user/list', name: 'userlist', component: userlist },
			{ path: 'video/list', name: 'videolist', component: videolist },
			{ path: 'class/list', name: 'classlist', component: classlist },
			{ path: 'file/list', name: 'filelist', component: filelist },
			{ path: 'photo/list', name: 'photolist', component: photolist },
		]
	},
	{ path: '/:pathMatch(.*)' , name: '404', redirect: '/login' },
];

const router = createRouter({
	history: createWebHistory(),
	routes
});

// ======================
// 🔥 修复后的路由守卫
// ======================
router.beforeEach((to, from, next) => {
	// ✅ 直接用 localStorage，不再用 vue-cookies / getCurrentInstance
	const originStr = localStorage.getItem('origin');
	const origin = originStr ? JSON.parse(originStr) : null;

	if (!origin && to.path !== '/login') {
		document.title = 'VideoHub 后台登录 ~';
		next('/login');
	} else {
		next();
	}
});

export default router;
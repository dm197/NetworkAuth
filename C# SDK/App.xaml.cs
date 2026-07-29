using System;
using System.Windows;
using System.Windows.Threading;

namespace NetworkAuthUI
{
    public partial class App : Application
    {
        protected override void OnStartup(StartupEventArgs e)
        {
            AppDomain.CurrentDomain.UnhandledException += CurrentDomain_UnhandledException;
            DispatcherUnhandledException += App_DispatcherUnhandledException;

            try
            {
                base.OnStartup(e);
                var window = new MainWindow();
                this.MainWindow = window;
                window.Show();
            }
            catch (Exception ex)
            {
                MessageBox.Show($"启动失败:\n{ex.Message}\n\n{ex.StackTrace}", "错误",
                    MessageBoxButton.OK, MessageBoxImage.Error);
                Shutdown(1);
            }
        }

        private void App_DispatcherUnhandledException(object sender, DispatcherUnhandledExceptionEventArgs e)
        {
            MessageBox.Show($"UI 线程异常:\n{e.Exception.Message}\n\n{e.Exception.StackTrace}", "错误",
                MessageBoxButton.OK, MessageBoxImage.Error);
            e.Handled = true;
        }

        private void CurrentDomain_UnhandledException(object sender, UnhandledExceptionEventArgs e)
        {
            var ex = e.ExceptionObject as Exception;
            MessageBox.Show($"致命异常:\n{ex?.Message}\n\n{ex?.StackTrace}", "错误",
                MessageBoxButton.OK, MessageBoxImage.Error);
        }
    }
}

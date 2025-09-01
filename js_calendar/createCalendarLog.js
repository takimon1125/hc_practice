export function createCalendarLog(calendarDate){
    // カレンダーの年と月を取得
    const year = calendarDate.getFullYear();
    const mounth = calendarDate.getMonth() + 1;
    // 月初の曜日を取得
    const nowMonthFirstDay = new Date(calendarDate.getFullYear(), calendarDate.getMonth(), 1).getDay();
    // 月末の日を取得
    const nowMonthLastDate = new Date(calendarDate.getFullYear(), calendarDate.getMonth() + 1, 0).getDate();
    // 一週間の日付を配列で定義
    const weekdays = [];
    // 一週間の日付を入れる
    for (let i = 0; i < nowMonthFirstDay; i++) {
        weekdays.push('  ');
    }
    // 今日の日付を取得
    const nowDate = new Date();
    // 年月を表示
    console.log(`      ${mounth}月 ${year}`);
    // 曜日を表示
    console.log(' 日 月 火 水 木 金 土');
    // 月の日付を出力する
    for (var date = 1; date <= nowMonthLastDate; date++){
        // 日を整形して出力する
        const calendarDatePadding =  (' ' + date).slice(-2);
        // 今日の日付の場合は白で色付け
        if (year == nowDate.getFullYear() && mounth == nowDate.getMonth() + 1 && date == nowDate.getDate()){
            const white   = '\x1b[47m';
            const reset   = '\x1b[0m';
            weekdays.push(white + calendarDatePadding + reset);
        }else{
            weekdays.push(calendarDatePadding);
        }
        // 土曜日または月末の場合は出力する。配列は初期化
        if(weekdays.length == 7 || date === nowMonthLastDate){
            console.log(' ' + weekdays.join(' '));
            weekdays.length = 0;
        }
    }
}